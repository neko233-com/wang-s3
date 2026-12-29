#!/usr/bin/env python3
"""Run exact atomic segment/checkpoint storage in owned tiny temp directories."""
import os,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parent.parent
compiler=os.environ.get("WANG_GATE_COMPILER","wang")
with tempfile.TemporaryDirectory(prefix='.wang-s3-download-',dir=ROOT) as temp:
    work=pathlib.Path(temp);vm=work/'vm';native=work/'native';output=work/'output'
    vm.mkdir();native.mkdir();output.mkdir()
    source=ROOT/'integration/DownloadStorage.wang'
    subprocess.run([compiler,'run',str(source),'--',vm.relative_to(ROOT).as_posix()],cwd=ROOT,check=True,timeout=30)
    subprocess.run([compiler,'build',str(source),'-o',str(output)],cwd=ROOT,check=True,timeout=60)
    executable=output/('wang-s3.exe' if os.name=='nt' else 'wang-s3')
    subprocess.run([str(executable),native.relative_to(ROOT).as_posix()],cwd=ROOT,check=True,timeout=30)
print('VM/native atomic storage, occupied and tamper recovery PASS')
