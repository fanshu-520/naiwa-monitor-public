import io,tarfile,json,hashlib,pathlib,datetime
def sha(b):return hashlib.sha256(b).hexdigest()
def add(t,n,b,m=0o644):
 i=tarfile.TarInfo(n);i.size=len(b);i.mode=m;t.addfile(i,io.BytesIO(b))
buf=io.BytesIO()
with tarfile.open(fileobj=buf,mode='w') as t:
 for d in ['bin','tmp','etc','etc/ssl','etc/ssl/certs']:
  i=tarfile.TarInfo(d);i.type=tarfile.DIRTYPE;i.mode=0o1777 if d=='tmp' else 0o755;t.addfile(i)
 for src,dst in [('wanagent','agent'),('cloudflared','cloudflared'),('busybox','bin/busybox'),('ca-certificates.crt','etc/ssl/certs/ca-certificates.crt'),('wan.sh','start.sh')]:
  b=pathlib.Path(src).read_bytes()
  if src=='wan.sh':b=b.replace(b'\r\n',b'\n')
  add(t,dst,b,0o755)
layer=buf.getvalue();digest=sha(layer)
cfg=json.dumps(dict(architecture='arm64',os='linux',created=datetime.datetime.now(datetime.timezone.utc).isoformat(),config={'User':'65534:65534','Env':['HOME=/tmp','PATH=/bin:/'],'Entrypoint':['/bin/busybox','sh','/start.sh']},rootfs=dict(type='layers',diff_ids=['sha256:'+digest]),history=[{'created_by':'Naiwa router monitor'}])).encode()
name=sha(cfg)+'.json'
with tarfile.open('wan.tar','w') as t:
 add(t,name,cfg);add(t,digest+'/layer.tar',layer);add(t,'manifest.json',json.dumps([dict(Config=name,RepoTags=['naiwa/wan:2.12.0'],Layers=[digest+'/layer.tar'])]).encode())
print(name[:12])
