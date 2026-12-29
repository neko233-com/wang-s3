#!/usr/bin/env python3
"""Independent Python S3 SigV4 peer. Only synthetic credentials, loopback, tiny body."""
import hashlib,hmac,os,pathlib,socket,subprocess,tempfile,threading
ROOT=pathlib.Path(__file__).resolve().parent.parent
ACCESS="EXAMPLEACCESS"
SECRET=b"synthetic-local-secret"
TOKEN="synthetic-token"
DATE="20261229T000000Z"
REGION="us-east-1"

def take(sock,n):
    data=bytearray()
    while len(data)<n:
        value=sock.recv(n-len(data))
        if not value: raise AssertionError("incomplete fixture message")
        data.extend(value)
    return bytes(data)

def sign(method,target,headers,body):
    path,sep,query=target.partition("?")
    auth=headers["authorization"]
    prefix="AWS4-HMAC-SHA256 Credential="+ACCESS+"/"+DATE[:8]+"/"+REGION+"/s3/aws4_request,SignedHeaders="
    assert auth.startswith(prefix)
    names,sig=auth[len(prefix):].split(",Signature=",1)
    keys=names.split(";")
    required={"host","x-amz-content-sha256","x-amz-date","x-amz-security-token"}
    assert required<=set(keys) and keys==sorted(set(keys))
    assert headers["x-amz-date"]==DATE and headers["x-amz-security-token"]==TOKEN
    payload=hashlib.sha256(body).hexdigest()
    assert headers["x-amz-content-sha256"]==payload
    canon=method+"\n"+path+"\n"+query+"\n"+"".join(k+":"+" ".join(headers[k].split())+"\n" for k in keys)+"\n"+names+"\n"+payload
    scope=DATE[:8]+"/"+REGION+"/s3/aws4_request"
    text="AWS4-HMAC-SHA256\n"+DATE+"\n"+scope+"\n"+hashlib.sha256(canon.encode()).hexdigest()
    key=b"AWS4"+SECRET
    for part in (DATE[:8],REGION,"s3","aws4_request"):key=hmac.new(key,part.encode(),hashlib.sha256).digest()
    assert hmac.compare_digest(sig,hmac.new(key,text.encode(),hashlib.sha256).hexdigest())

def peer(listener,mode,errors):
    try:
        conn,_=listener.accept()
        with conn:
            conn.settimeout(3)
            head=bytearray()
            while not head.endswith(b"\r\n\r\n"):
                if len(head)>=65536:raise AssertionError("request head cap")
                head.extend(take(conn,1))
            request,*raw=head[:-4].decode("ascii").split("\r\n")
            method,target,version=request.split(" ");assert version=="HTTP/1.1"
            headers={}
            for line in raw:
                k,v=line.split(":",1);k=k.lower();assert k not in headers;headers[k]=v.strip()
            size=int(headers.get("content-length","0"));assert size<=4
            body=take(conn,size)
            sign(method,target,headers,body)
            if mode=="put":
                assert method=="PUT" and target=="/bucket/%E7%A9%BA%20%25//object?versionId=a%2Bb"
                assert body==bytes.fromhex("00ff807f")
                assert "content-type" in headers and headers["host"]==f"127.0.0.1:{listener.getsockname()[1]}"
                conn.sendall(b'HTTP/1.1 200 OK\r\nETag: "object-v1"\r\nContent-Length: 0\r\n\r\n')
            else:
                assert method=="GET" and target=="/bucket/large" and not body
                assert headers["range"]=="bytes=1099511627772-1099511627775"
                assert headers["if-match"]=='"object-v1"'
                status=b"206 Partial Content";range_header=b"bytes 1099511627772-1099511627775/1099511627776";etag=b'"object-v1"'
                if mode=="wrong_range":range_header=b"bytes 1-4/1099511627776"
                if mode=="wrong_etag":etag=b'"object-v2"'
                if mode=="redirect":status=b"302 Found"
                response=b"HTTP/1.1 "+status+b"\r\nContent-Range: "+range_header+b"\r\nETag: "+etag+b"\r\nContent-Length: 4\r\n\r\n"
                if mode=="duplicate":response=response[:-2]+b"ETag: \"object-v1\"\r\n\r\n"
                if mode=="redirect":response=b"HTTP/1.1 302 Found\r\nLocation: http://127.0.0.1:9/other\r\nContent-Length: 0\r\n\r\n"
                conn.sendall(response)
                if mode=="truncate":conn.sendall(b"\x00")
                elif mode!="redirect":conn.sendall(bytes.fromhex("00ff807f"))
        listener.settimeout(0.15)
        try:
            extra,_=listener.accept();extra.close();raise AssertionError("unexpected retry")
        except TimeoutError: pass
    except BaseException as exc: errors.append(exc)

def main():
    compiler=os.environ.get("WANG_GATE_COMPILER","wang")
    with tempfile.TemporaryDirectory(prefix="wang-s3-peer-") as d:
        w=pathlib.Path(d)
        subprocess.run([compiler,"build",str(ROOT/"integration/LocalPeer.wang"),"-o",str(w)],check=True,timeout=60)
        native=w/("wang-s3.exe" if os.name=="nt" else "wang-s3")
        if not native.is_file(): native=w/("main.exe" if os.name=="nt" else "main")
        assert native.is_file(),"expected native fixture binary"
        cases=("put","range","wrong_range","wrong_etag","redirect","truncate","duplicate")
        for lane in ("vm","native"):
            for mode in cases:
                errors=[]
                with socket.socket() as listener:
                    listener.bind(("127.0.0.1",0));listener.listen(2);listener.settimeout(4)
                    endpoint=f"127.0.0.1:{listener.getsockname()[1]}"
                    t=threading.Thread(target=peer,args=(listener,mode,errors));t.start()
                    command=[compiler,"run",str(ROOT/"integration/LocalPeer.wang"),"--",mode,endpoint] if lane=="vm" else [str(native),mode,endpoint]
                    result=subprocess.run(command,cwd=ROOT,capture_output=True,timeout=8)
                    t.join(5);assert not t.is_alive()
                    assert not errors,(lane,mode,str(errors[0]) if errors else "")
                    assert result.returncode==0,(lane,mode,result.returncode)
                    print(lane,mode,"PASS")
if __name__=="__main__":main()
