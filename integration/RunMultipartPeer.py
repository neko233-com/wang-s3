#!/usr/bin/env python3
"""Independent signed four-byte multipart lifecycle peer, no remote service."""
import os,pathlib,socket,subprocess,tempfile,threading,xml.etree.ElementTree as ET
from RunLocalPeer import sign,take
ROOT=pathlib.Path(__file__).resolve().parent.parent
PATH='/fixture/%E7%A9%BA%26x';TOKEN='a%2B%2F%3D%252F%26x';NS='http://s3.amazonaws.com/doc/2006-03-01/'
INIT=f'<InitiateMultipartUploadResult xmlns="{NS}"><Bucket>fixture</Bucket><Key>空&amp;x</Key><UploadId>a+/=%2F&amp;x</UploadId></InitiateMultipartUploadResult>'.encode()
DONE=f'<CompleteMultipartUploadResult xmlns="{NS}"><Location>http://127.0.0.1:9/never</Location><Bucket>fixture</Bucket><Key>空&amp;x</Key><ETag>&quot;combined-1&quot;</ETag></CompleteMultipartUploadResult>'.encode()
def response(conn,status,data=b'',extra=b''):
    conn.sendall(b'HTTP/1.1 '+status+b'\r\nContent-Type: application/xml\r\nContent-Length: '+str(len(data)).encode()+b'\r\n'+extra+b'\r\n'+data)
def peer(listener,mode,errors):
    try:
        operations=[] if mode=='large_refusal' else ['init'] if mode=='init_error' else ['init','abort'] if mode=='abort' else ['init','part'] if mode=='part_duplicate' else ['init','part','complete']
        for operation in operations:
            conn,_=listener.accept()
            with conn:
                conn.settimeout(3);head=bytearray()
                while not head.endswith(b'\r\n\r\n'):
                    assert len(head)<65536;head.extend(take(conn,1))
                line,*raw=head[:-4].decode('ascii').split('\r\n');method,target,version=line.split(' ');assert version=='HTTP/1.1';headers={}
                for line in raw:k,v=line.split(':',1);k=k.lower();assert k not in headers;headers[k]=v.strip()
                assert headers['host']==f'127.0.0.1:{listener.getsockname()[1]}';size=int(headers.get('content-length','0'));assert size<=1024;body=take(conn,size);sign(method,target,headers,body)
                if operation=='init':
                    assert method=='POST' and target==PATH+'?uploads=' and not body
                    response(conn,b'200 OK',b'<Error><Code>InternalError</Code></Error>' if mode=='init_error' else INIT)
                elif operation=='part':
                    assert method=='PUT' and target==PATH+'?partNumber=1&uploadId='+TOKEN and body==bytes.fromhex('00ff807f')
                    response(conn,b'200 OK',extra=b'ETag: "part1"\r\n'+(b'etag: "part1"\r\n' if mode=='part_duplicate' else b''))
                elif operation=='abort':
                    assert method=='DELETE' and target==PATH+'?uploadId='+TOKEN and not body;response(conn,b'204 No Content')
                else:
                    assert method=='POST' and target==PATH+'?uploadId='+TOKEN;root=ET.fromstring(body);assert root.tag=='{'+NS+'}CompleteMultipartUpload';part=root.find('{'+NS+'}Part');assert len(root)==1 and part.findtext('{'+NS+'}PartNumber')=='1' and part.findtext('{'+NS+'}ETag')=='"part1"'
                    if mode=='complete_error':response(conn,b'200 OK',b'<Error><Code>InternalError</Code></Error>')
                    elif mode=='complete_redirect':response(conn,b'302 Found',extra=b'Location: http://127.0.0.1:9/never\r\n')
                    elif mode=='complete_truncate':conn.sendall(b'HTTP/1.1 200 OK\r\nContent-Type: application/xml\r\nContent-Length: 100\r\n\r\n<partial>')
                    else:response(conn,b'200 OK',DONE)
        listener.settimeout(.3)
        try:extra,_=listener.accept();extra.close();raise AssertionError('unexpected retry/dispatch')
        except TimeoutError:pass
    except BaseException as e:errors.append(e)
def main():
    compiler=os.environ.get('WANG_GATE_COMPILER','wang')
    with tempfile.TemporaryDirectory(prefix='wang-s3-multipart-') as output:
        subprocess.run([compiler,'build',str(ROOT/'integration/MultipartPeer.wang'),'-o',output],check=True,timeout=60)
        native=pathlib.Path(output)/('wang-s3.exe' if os.name=='nt' else 'wang-s3');assert native.is_file()
        for lane in ('vm','native'):
            for mode in ('complete','abort','large_refusal','init_error','part_duplicate','complete_error','complete_redirect','complete_truncate'):
                errors=[]
                with socket.socket() as listener:
                    listener.bind(('127.0.0.1',0));listener.listen(4);listener.settimeout(4);endpoint=f'127.0.0.1:{listener.getsockname()[1]}'
                    t=threading.Thread(target=peer,args=(listener,mode,errors));t.start();command=[compiler,'run',str(ROOT/'integration/MultipartPeer.wang'),'--',mode,endpoint] if lane=='vm' else [str(native),mode,endpoint];result=subprocess.run(command,capture_output=True,timeout=12);t.join(5);assert not t.is_alive() and not errors,(lane,mode,errors);assert result.returncode==0,(lane,mode,result.returncode,result.stderr.decode(errors='replace'));print(lane,mode,'PASS',flush=True)
if __name__=='__main__':main()
