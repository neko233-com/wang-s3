#!/usr/bin/env python3
"""External held reader handle inaccessible by direct/reflection access. No network."""
import os,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parent.parent
compiler=os.environ.get("WANG_GATE_COMPILER","wang")
start='import s3; import s3_https;\nfn main(){const plan=s3.PlanMultipart("fixture","large",4,5242880);const owner=s3_https.OpenMultipartSource("missing-fixture",plan);'
with tempfile.TemporaryDirectory(prefix="wang-s3-source-private-") as temp:
    root=pathlib.Path(temp);(root/"src").mkdir()
    (root/"wang.toml").write_text('[package]\nname="source-private"\nversion="0.1.0"\nentry="src/Main.wang"\n[dependencies]\ns3={path="'+str(ROOT.parent)+'"}\ns3_https={path="'+str(ROOT)+'"}\n')
    for expression in ['AssertEq(owner.handle,0);','Reflect.FieldSet(owner,"handle",0);','const other=Reflect.New("MultipartSource");']:
        (root/"src/Main.wang").write_text(start+expression+'}\n')
        run=subprocess.run([compiler,"check",str(root)],capture_output=True,text=True,timeout=30)
        assert run.returncode and 'E_PRIVATE_FIELD_SCOPE' in run.stdout+run.stderr,run.stdout+run.stderr
    (root/"src/Main.wang").write_text(start+'Assert(!owner.Ready());Assert(!Reflect.Fields("MultipartSource").Contains("handle"));}\n')
    subprocess.run([compiler,"run",str(root)],check=True,timeout=30)
print("held source handle private direct/reflect/construct refusal PASS")
