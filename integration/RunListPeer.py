#!/usr/bin/env python3
"""Independent signed ListObjectsV2 HTTP page fixture; synthetic credentials only."""
import os,pathlib,socket,subprocess,tempfile,threading
from RunLocalPeer import sign,take
ROOT=pathlib.Path(__file__).resolve().parent.parent
OPEN=b'<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">'
BASE=b'<Name>fixture</Name><Prefix>%E7%A9%BA%2F</Prefix><Delimiter>%2F</Delimiter><MaxKeys>2</MaxKeys><EncodingType>url</EncodingType>'
FIRST=OPEN+BASE+b'<KeyCount>2</KeyCount><IsTruncated>true</IsTruncated><Contents><Key>%E7%A9%BA%2Fa%2B%25%26</Key><Size>1099511627776</Size><ETag>&quot;v1&quot;</ETag><LastModified>2026-12-29T00:00:00Z</LastModified><StorageClass>STANDARD</StorageClass></Contents><CommonPrefixes><Prefix>%E7%A9%BA%2Fsub%2F</Prefix></CommonPrefixes><NextContinuationToken>a+/=%2F&amp;x</NextContinuationToken></ListBucketResult>'
SECOND=OPEN+BASE+b'<KeyCount>0</KeyCount><IsTruncated>false</IsTruncated><ContinuationToken>a+/=%2F&amp;x</ContinuationToken></ListBucketResult>'
QUERY='delimiter=%2F&encoding-type=url&list-type=2&max-keys=2&prefix=%E7%A9%BA%2F'
def peer(listener,mode,errors):
    try:
        conn,_=listener.accept()
        with conn:
            conn.settimeout(3);head=bytearray()
            while not head.endswith(b"\r\n\r\n"):
                assert len(head)<65536;head.extend(take(conn,1))
            line,*raw=head[:-4].decode('ascii').split('\r\n');method,target,version=line.split(' ');assert method=='GET' and version=='HTTP/1.1'
            headers={}
            for line in raw:
                k,v=line.split(':',1);k=k.lower();assert k not in headers;headers[k]=v.strip()
            assert headers['host']==f'127.0.0.1:{listener.getsockname()[1]}' and headers.get('content-length','0')=='0'
            assert target=='/fixture?'+('continuation-token=a%2B%2F%3D%252F%26x&' if mode=='second' else '')+QUERY
            sign(method,target,headers,b'')
            data=SECOND if mode=='second' else FIRST;media=b'application/xml';status=b'200 OK'
            if mode=='wrong_scope':data=data.replace(b'<Name>fixture</Name>',b'<Name>other</Name>')
            if mode=='xml_error':data=b'<Error><Code>AccessDenied</Code></Error>'
            if mode=='duplicate':data=data.replace(b'<MaxKeys>2</MaxKeys>',b'<MaxKeys>2</MaxKeys><MaxKeys>2</MaxKeys>')
            if mode=='media':media=b'text/html'
            if mode=='redirect':status=b'302 Found';data=b''
            response=b'HTTP/1.1 '+status+b'\r\nContent-Type: '+media+b'\r\nContent-Length: '+str(len(data)).encode()+b'\r\n'
            if mode=='redirect':response+=b'Location: http://127.0.0.1:9/forbidden\r\n'
            conn.sendall(response+b'\r\n'+(data[:10] if mode=='truncate' else data))
        listener.settimeout(.15)
        try:extra,_=listener.accept();extra.close();raise AssertionError('unexpected retry')
        except TimeoutError:pass
    except BaseException as e:errors.append(e)
def main():
    compiler=os.environ.get('WANG_GATE_COMPILER','wang')
    with tempfile.TemporaryDirectory(prefix='wang-s3-list-') as output:
        subprocess.run([compiler,'build',str(ROOT/'integration/ListPeer.wang'),'-o',output],check=True,timeout=60)
        native=pathlib.Path(output)/('wang-s3.exe' if os.name=='nt' else 'wang-s3');assert native.is_file()
        for lane in ('vm','native'):
            for mode in ('first','second','wrong_scope','xml_error','duplicate','media','redirect','truncate'):
                errors=[]
                with socket.socket() as listener:
                    listener.bind(('127.0.0.1',0));listener.listen(2);listener.settimeout(4);endpoint=f'127.0.0.1:{listener.getsockname()[1]}'
                    t=threading.Thread(target=peer,args=(listener,mode,errors));t.start()
                    command=[compiler,'run',str(ROOT/'integration/ListPeer.wang'),'--',mode,endpoint] if lane=='vm' else [str(native),mode,endpoint]
                    result=subprocess.run(command,capture_output=True,timeout=8);t.join(5);assert not t.is_alive() and not errors,(lane,mode,errors)
                    assert result.returncode==0,(lane,mode,result.returncode,result.stderr.decode(errors='replace'))
                    print(lane,mode,'PASS',flush=True)
if __name__=='__main__':main()
