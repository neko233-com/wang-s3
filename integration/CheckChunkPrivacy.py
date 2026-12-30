#!/usr/bin/env python3
"""Actual external direct/reflection private signing-key refusal. No network."""
import os,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parent.parent
compiler=os.environ.get("WANG_GATE_COMPILER","wang")
start='import S3;\nfn main(){const signer=S3.PrepareChunkedPut("fixture.example","/object",List.New(),Map.New(),4,"EXAMPLEACCESS","synthetic-local-secret","","us-east-1","20261229T000000Z");'
with tempfile.TemporaryDirectory(prefix="wang-s3-chunk-private-") as temp:
    root=pathlib.Path(temp);(root/"src").mkdir()
    (root/"wang.toml").write_text('[package]\nname="chunk-private"\nversion="0.1.0"\nentry="src/Main.wang"\n[dependencies]\nS3={path="'+str(ROOT)+'"}\n')
    for expression in ['AssertEq(signer.key,"");','Reflect.FieldSet(signer,"key","");','const other=Reflect.New("ChunkSigner");']:
        (root/"src/Main.wang").write_text(start+expression+'}\n')
        run=subprocess.run([compiler,"check",str(root)],capture_output=True,text=True,timeout=30)
        diagnostic=run.stdout+run.stderr;assert run.returncode and 'E_PRIVATE_FIELD_SCOPE' in diagnostic,diagnostic
    (root/"src/Main.wang").write_text(start+'Assert(!Reflect.Fields("ChunkSigner").Contains("key"));}\n')
    subprocess.run([compiler,"run",str(root)],check=True,timeout=30)
print("direct, reflective write, construction refused; reflected fields omit key")
