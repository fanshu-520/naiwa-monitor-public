const $=id=>document.getElementById(id),dialog=document.querySelector('dialog'),paths={
sun:'M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5 M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0',
moon:'M20 15A9 9 0 0 1 9 4a9 9 0 1 0 11 11Z',
grid:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
list:'M3 5h2m4 0h12M3 12h2m4 0h12M3 19h2m4 0h12',
search:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0M15 15l6 6',
servers:'M3 3h18v7H3zM3 14h18v7H3zM7 6.5h1M7 17.5h1',
world:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0 M2 12h20M12 2Q3 12 12 22Q21 12 12 2Z',
down:'M12 3v17m-7-7 7 7 7-7',up:'M12 21V4m-7 7 7-7 7 7'};
function icon(k,s=18){return '<svg class="'+k+'" width="'+s+'" height="'+s+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="'+paths[k]+'"/></svg>'}
const safe=t=>String(t??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt()+';'),num=v=>Number.isFinite(+v)?Math.max(+v,0):0;
function bytes(v,speed=false){let i=0;v=num(v);while(v>=1024&&i<5){v/=1024;i++}return [v.toFixed(i?2:0),['B','KB','MB','GB','TB','PB'][i]+(speed?'/s':'')]}
function age(t){return (t>=86400?Math.floor(t/86400)+' 天 ':'')+Math.floor(t/3600%24)+' 小时'+(t<3600?' '+Math.floor(t/60)+' 分':'')}
let nodes=[],hist=new Map(),selected=null,rows=localStorage.rows==='1',light=localStorage.light==='1',connected=false;
let latest=0, failed=false;
async function connect(){
 try{
  const r=await fetch('/live.json',{credentials:'omit',cache:'no-store',signal:AbortSignal.timeout(8000)});
  if(!r.ok)throw Error();
  const d=await r.json(), clock=Date.parse(r.headers.get('date'))||Date.now();
  if(!Number.isFinite(d.now)||!Array.isArray(d.nodes)||Math.abs(clock-d.now)>18000)throw Error();
  if(latest!==d.now||!connected){
   nodes=d.nodes.map(n=>({...n,cc:n.cc||'',t:num(n.minutes)*60,cpu:num(n.cpu),up:num(n.up),down:num(n.down)}));
   connected=true;failed=false;latest=d.now;
   const present=new Set(nodes.map(n=>n.id));
   for(const id of hist.keys())if(!present.has(id)){hist.delete(id);uplink.delete(id)}
   update()
  }
 }catch{
  failed=true;connected=false;nodes=[];hist.clear();uplink.clear();if(selected!==null)dialog.close();update()
 }finally{setTimeout(connect,document.hidden?8000:2000)}
}
const uplink=new Map();
function update(){document.body.classList.toggle("live",connected);$("login").textContent="管理后台 ↗";
 for(let n of nodes){let a=hist.get(n.id)||[];a.push(n.on?n.down:0);hist.set(n.id,a.slice(-45));uplink.set(n.id,[...(uplink.get(n.id)||[]),n.on?n.up:0].slice(-45))}
 const live=nodes.filter(n=>n.on),sum=k=>bytes(live.reduce((a,n)=>a+n[k],0),true);
 $('status').textContent=connected?'实时连接':failed?'重新连接中':'正在连接';
 $('stats').innerHTML=[['servers','在线节点',live.length,'/ '+nodes.length],['world','覆盖地区',new Set(nodes.map(n=>n.cc).filter(Boolean)).size,'个'],['down','总下行速率',...sum('down')],['up','总上行速率',...sum('up')]].map(([i,label,v,u])=>'<div class="stat"><span>'+icon(i,17)+label+'</span><b>'+(connected?v:'—')+'</b><small>'+(connected?u:'')+'</small></div>').join('');
 render();if(selected!==null&&dialog.open)detail(selected)
}
function spark(n){let a=hist.get(n.id),max=Math.max(...a,1),points=a.map((v,i)=>(44-a.length+1+i)*3+','+(31-28*v/max)).join(' ');return '<svg class="spark" viewBox="0 0 132 34" preserveAspectRatio="none" aria-label="下行速率趋势"><defs><linearGradient id="g'+n.id+'" x2="0" y2="1"><stop stop-color="#ae90ff" stop-opacity=".5"/><stop offset="1" stop-color="#ae90ff" stop-opacity="0"/></linearGradient></defs><polygon points="'+points+' 132,34 '+(45-a.length)*3+',34" fill="url(#g'+n.id+')"/><polyline points="'+points+'" fill="none" stroke="'+(n.on?'#b396fc':'#51627d')+'" stroke-width="1.7" stroke-linejoin="round"/></svg>'}
function isHome(n){return n.id===0}
function rate(n,v){if(!n.on)return '—';if(!isHome(n))return bytes(v,true).join(' ');return (8*v/1e6).toFixed(v<125000?3:2)+' Mbps'}
function bandwidth(m){return m>=1000?(m/1000)+' Gbps':m>0?m+' Mbps':'未填写'}
function volume(x,binary=false){
 let i=0,base=binary?1024:1000
 while(x>=base&&i<4){x/=base;i++}
 return (i?x.toFixed(i===4&&x<100?4:x<10?2:1):String(x))+' '+(binary?['B','KiB','MiB','GiB','TiB']:['B','KB','MB','GB','TB'])[i]
}
function bill(u){
 const unit=u.unit||'GB',size={GB:1e9,TB:1e12,GiB:2**30,TiB:2**40}[unit]||1e9
 const used=u.mode==='out'?u.out:u.mode==='in'?u.in:u.in+u.out
 const label=u.mode==='out'?'出站':u.mode==='in'?'入站':'双向'
 const cap=u.gb*size,ratio=cap?100*used/cap:0,fmt=x=>volume(x,unit.includes('i'))
 const days=u.expiry?Math.round((Date.parse(u.expiry+'T00:00:00Z')-Math.floor(((latest||Date.now())+28800000)/86400000)*86400000)/86400000):null
 return {label,used,cap,ratio,fmt,limit:u.gb?u.gb+' '+unit:'未设置',days,until:days===null?'未设置':days<0?'已到期':days===0?'今天到期':'还剩 '+days+' 天'}
}
function quota(n){
 const u=n.info?.usage;if(!u||!u.start)return ''
 const b=bill(u),level=b.ratio>=100?'exhausted':b.ratio>=80?'caution':''
 return '<div class="quota '+level+'"><div><span>本期'+b.label+' · 估算</span><strong>'+b.fmt(b.used)+(b.cap?' / '+safe(b.limit):'')+'</strong></div>'+
 (b.cap?'<div class="rail"><span style="width:'+Math.min(100,b.ratio)+'%"></span></div><div><span>'+(b.ratio>=100?'已达上限':b.ratio>=80?'接近上限':'剩余额度')+'</span><strong>'+b.fmt(Math.max(0,b.cap-b.used))+' · 已用 '+(b.ratio>0&&b.ratio<0.01?'&lt;0.01':b.ratio.toFixed(2))+'%</strong></div>':'')+
 (u.ceiling?'<div><span>带宽上限</span><strong>'+bandwidth(u.ceiling)+'</strong></div>':'')+
 (u.expiry?'<div class="'+(b.days<=7?'urgent':'')+'"><span>到期 '+safe(u.expiry)+'</span><strong>'+b.until+'</strong></div>':'')+'</div>'
}
function usageDetails(n){
 const u=n.info?.usage;if(!u)return []
 let b=bill(u)
 return [['统计起点',u.start||'等待上报'],['账期起始（UTC+8）',u.since],['本期下载',b.fmt(u.in)],['本期上传',b.fmt(u.out)],['本期合计',b.fmt(u.in+u.out)],['累计双向流量',b.fmt(u.total)],['本期'+b.label+'额度',b.limit],...(b.cap?[[b.used>b.cap?'超出额度':'剩余额度',b.fmt(Math.abs(b.cap-b.used))]]:[]),['带宽上限',u.ceiling?bandwidth(u.ceiling):'未设置'],['合约到期',u.expiry?u.expiry+' · '+b.until:'未设置']]
}
function processor(n){
 const name=n.cpuModel||n.arch
 if(!name)return ''
 return '<div class="processor"><span>CPU</span><b>'+safe(name)+'</b>'+(!n.cpuModel?'<small>型号未上报</small>':'')+'</div>'
}
function facts(n){
 const m=n.info;if(!m)return processor(n)
 const p=m.provider||(m.asn?'AS'+m.asn:'未知网络')
 return '<div class="facts"><div>'+icon('world',19)+'<span><small>'+(isHome(n)?'运营商':'网络厂商')+'</small><b>'+safe(p)+'</b></span></div><div>'+icon('up',18)+'<span><small>标称带宽</small><b>'+bandwidth(m.mbps)+'</b></span></div></div>'+processor(n)
}
function area(m){return [m.country,m.region].filter(Boolean).join(' · ')}
function broadband(n,flag){
 const data=[hist.get(n.id)||[],uplink.get(n.id)||[]],top=Math.max(1,...data.flat());
 const lines=data.map((a,i)=>'<polyline vector-effect="non-scaling-stroke" stroke="'+(i?'#b695ff':'#45cdb6')+'" points="'+a.map((v,j)=>[(45-a.length+j)*10,44-40*v/top].join(',')).join(' ')+'"/>').join('')
 return '<div><div class="name">'+flag+'<strong>'+safe(n.name)+'</strong><span class="badge">'+(n.on?'在线':'离线')+'</span></div><div class="os">'+(n.info?safe(area(n.info))+' · '+String(n.info.serial).padStart(2,'0')+'　·　':'')+'WAN 实时用量</div>'+facts(n)+'</div><div class="rates">'+[['down','下载',n.down],['up','上传',n.up]].map(([i,title,v])=>'<div><span>'+icon(i,16)+title+'</span><b>'+rate(n,v).replace(' Mbps','<small> Mbps</small>')+'</b></div>').join('')+'</div><svg class="wan-chart" viewBox="0 0 440 48" preserveAspectRatio="none" aria-label="最近 45 次采样的下载和上传速率" fill="none" stroke-width="1.8" stroke-linejoin="round">'+lines+'</svg>'
}
function flagImage(code,decorative=false){
 const cc=String(code||'').trim().toUpperCase()
 const src=Object.hasOwn(flags,cc)?flags[cc]:flags.XX
 return src?'<img class="country-flag" alt="'+(decorative?'':safe(cc))+'" src="'+src+'">':icon('world',18)
}
function card(n){let flag=isHome(n)?'<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="var(--blue)" stroke-width="1.8" stroke-linejoin="round"><path d="M3 10 12 3l9 7v10H3Z"/><path d="M7 12q5-4 10 0m-8 3q3-2 6 0m-3 2v1"/></svg>':flagImage(n.cc);
if(isHome(n))return broadband(n,flag);return '<div><div class="name">'+flag+'<strong>'+safe(n.name)+'</strong><span class="badge">'+(n.on?'在线':'离线')+'</span></div><div class="os">'+(n.on?'已运行 '+age(n.t):'暂无上报')+'</div>'+facts(n)+'</div><div class="meters">'+[['CPU',n.cpu,'#ad93fc'],['内存',n.ram,'#26d2bc'],['磁盘',n.disk,'#efb26b']].map(([k,v,c])=>'<div class="meter"><span>'+k+'</span><i><em style="--c:'+c+';width:'+(n.on?Math.min(100,v):0)+'%"></em></i><b>'+(n.on&&v!==null?v.toFixed(1)+'%':'—')+'</b></div>').join('')+'</div><div class="speed">'+icon('down',16)+rate(n,n.down)+icon('up',16)+rate(n,n.up)+spark(n)+'</div>'}
const pick={country:'',provider:''}
function groupKey(n,k){return n.info?.[k]||(k==='country'?n.cc:'')||'未知'}
function categories(){
 const box=$('categories');if(!box)return
 const parts=[]
 for(const [k,title] of [['country','国家 / 地区'],['provider','网络厂商']]){
 const groups=new Map()
 for(const n of nodes){const name=groupKey(n,k);groups.set(name,(groups.get(name)||0)+1)}
 if(nodes.length&&pick[k]&&!groups.has(pick[k]))pick[k]=''
 const opts=[['',nodes.length],...Array.from(groups).sort((a,b)=>b[1]-a[1]||a[0].localeCompare(b[0],'zh-CN'))]
 parts.push('<div role="group" aria-label="'+title+'"><span>'+title+'</span>'+opts.map(([v,count])=>'<button type="button" data-group="'+k+'" data-key="'+safe(v)+'" aria-pressed="'+(pick[k]===v)+'">'+(!v?'':k==='provider'?icon('world',19):flagImage(nodes.find(n=>groupKey(n,k)===v)?.cc,true))+safe(v||'全部')+'<small>'+count+'</small></button>').join('')+'</div>')
 }
 const markup=parts.join('')
 if(box._markup!==markup){box.innerHTML=markup;box._markup=markup}
}
if($('categories'))$('categories').onclick=e=>{
 const el=e.target.closest('button[data-group]');if(!el)return
 const {group,key}=el.dataset;pick[group]=pick[group]===key?'':key
 render()
 Array.from($('categories').querySelectorAll('button')).find(b=>b.dataset.group===group&&b.dataset.key===key)?.focus({preventScroll:true})
}
function render(){
 categories()
 let f=$('filter').value,q=$('q').value.trim().toLowerCase(),a=nodes.filter(n=>(!pick.country||pick.country===groupKey(n,'country'))&&(!pick.provider||pick.provider===groupKey(n,'provider'))&&(f==='all'||n.on===(f==='on'))&&[n.name,n.cc,n.cpuModel,n.arch,n.info?.country,n.info?.region,n.info?.provider,n.info?.asn?'AS'+n.info.asn:''].join(' ').toLowerCase().includes(q)),box=$('cards');
 $('count').textContent=a.length;box.className=rows?'rows':'';
 for(let id of ['list','grid']){$(id).innerHTML=icon(id);$(id).className=(id==='list')===rows?'active':''}
 if(!a.length){box.innerHTML='<div class="empty">'+(!connected?(failed?'暂时无法获取实时数据，正在自动重连。':'正在获取节点状态…'):nodes.length?'没有匹配的节点':'暂无节点')+'</div>';return}
 if(box.querySelector('.empty'))box.replaceChildren();
 a.forEach((n,i)=>{let el=box.children[i]||document.createElement('article');if(!el.parentNode)box.append(el);el.tabIndex=0;el.setAttribute('role','button');el.className='card'+(n.on?'':' offline');el.innerHTML=card(n)+quota(n);el.onclick=()=>detail(n.id);el.onkeydown=e=>{if(['Enter',' '].includes(e.key)){e.preventDefault();el.click()}}});while(box.children.length>a.length)box.lastChild.remove()
}
function show(title,body){$('title').textContent=title;$('content').innerHTML=body;if(!dialog.open)dialog.showModal()}
function detail(id){selected=id;let n=nodes.find(x=>x.id===id);if(!n)return show('节点不可用','<p>未收到这个节点的数据。</p>');
const stats=[['下载速率',rate(n,n.down)],['上传速率',rate(n,n.up)]];
if(n.info){const m=n.info;stats.unshift(['出口地区',area(m)],['国家或地区序号',String(m.serial).padStart(2,'0')],['网络归属',m.provider||'未知'],['ASN',m.asn?'AS'+m.asn:'未知'],['标称带宽',bandwidth(m.mbps)])}
stats.push(['CPU 型号',n.cpuModel||'未上报'],['架构',n.arch||'未知'])
if(!isHome(n)&&n.on){
 stats.push(['运行时长',age(n.t)]);
 for(const [key,label] of [['cpu','CPU'],['ram','内存'],['disk','磁盘']])stats.push([label,n[key]==null?'—':n[key].toFixed(1)+'%'])
}
stats.push(...usageDetails(n));show(n.name,'<p>'+(n.on?'在线':'离线')+(isHome(n)?' · WAN 口':'')+'</p>'+stats.map(([k,v])=>'<div class="flex'+(k==='CPU 型号'?' processor-detail':'')+'">'+k+'<b>'+safe(v)+'</b></div>').join('')+'<p class="estimate">按网卡流量估算，仅含已采集时段。共享额度和实际计费以服务商账单为准。</p>')}
$('close').onclick=()=>dialog.close();dialog.onclick=e=>{if(e.target===dialog&&e.clientX<dialog.getBoundingClientRect().left)dialog.close()};
$('q').oninput=$('filter').onchange=render;
for(let k of ['grid','list'])$(k).onclick=()=>{rows=k==='list';localStorage.rows=+rows;render()};
$('search').insertAdjacentHTML('afterbegin',icon('search',17));
function theme(){document.body.classList.toggle('light',light);$('mode').innerHTML=icon(light?'moon':'sun',21);drawBase()}
$('mode').onclick=()=>{light=!light;localStorage.light=+light;theme()};
function clock(){$('time').textContent=new Date().toLocaleTimeString('en-GB',{hour12:false})}clock();setInterval(clock,1000);
const canvas=$('map'),ctx=canvas.getContext('2d'),base=document.createElement('canvas'),b=base.getContext('2d');
let W,H,R;
function proj([lat,lon]){return [W*(.49+lon/381),H*(.57-lat/151)]}
function drawBase(){
 W=canvas.clientWidth;H=canvas.clientHeight;R=Math.min(devicePixelRatio,2);
 base.width=canvas.width=W*R;base.height=canvas.height=H*R;b.scale(R,R);ctx.scale(R,R);
 let path=new Path2D();
 for(let ring of land){ring.forEach(([x,y],i)=>path[i?'lineTo':'moveTo'](...proj([y,x])));path.closePath()}
 let g=b.createLinearGradient(0,0,W,0);g.addColorStop(0,'transparent');g.addColorStop(.17,light?'#ae9ade':'#65569b');g.addColorStop(.75,light?'#8975c5':'#9181d2');g.addColorStop(1,'transparent');
 b.fillStyle=g;b.save();b.clip(path);let step=W>540?4:3;
 for(let x=0;x<W;x+=step)for(let y=0;y<H;y+=step){b.beginPath();b.arc(x,y,step*.31,0,7);b.fill()}b.restore();
 for(let i=0;i<170;i++){b.fillStyle='rgba(94,161,255,'+(.12+(i%5)*.07)+')';b.fillRect(W*((i*53.123)%100)/100,H*((i*i*3.731)%100)/100,1.4,1.4)}
}
let last=0;
function paint(t){requestAnimationFrame(paint);if(t-last<45||document.hidden)return;last=t;if(matchMedia('(prefers-reduced-motion: reduce)').matches)t=0;
 ctx.clearRect(0,0,W,H);ctx.drawImage(base,0,0,W,H);
 let pts=new Map();for(let n of nodes){let xy=countries[n.cc];if(xy&&(!pts.has(n.cc)||n.on))pts.set(n.cc,[...proj(xy),n.on])}
 let a=[...pts.values()];if(!a.length)return;
 let [x,y]=a.find(p=>p[2])||a[0];
 for(let [i,[u,v,on]] of a.entries()){
 if(x===u&&y===v)continue;
 let X=(x+u)/2,Y=Math.max(-H*.14,Math.min(v,y)-Math.min(W*.19,Math.hypot(x-u,y-v)*.47));
 ctx.beginPath();ctx.moveTo(x,y);ctx.quadraticCurveTo(X,Y,u,v);ctx.strokeStyle=on?'#509affdc':'#6989b877';ctx.lineWidth=1.25;ctx.shadowColor='#087aff';ctx.shadowBlur=6;ctx.stroke();
 if(on){let f=(t/4200+i*.31)%1,r=1-f;ctx.beginPath();ctx.arc(x*r*r+2*X*f*r+u*f*f,y*r*r+2*Y*f*r+v*f*f,1.9,0,7);ctx.fillStyle='#d0f6ff';ctx.fill()}
 }
 for(let [u,v,on] of a){let c=on?'#50dfc2':'#ff717e';ctx.shadowColor=c;ctx.shadowBlur=12;
 for(let [r,color] of [[12,c+'35'],[6,c],[3,'#fff']]){ctx.fillStyle=color;ctx.beginPath();ctx.arc(u,v,r,0,7);ctx.fill()}ctx.shadowBlur=0;ctx.strokeStyle=c+'aa';
 ctx.beginPath();ctx.arc(u,v,10+3*Math.sin(t/650+u),0,7);ctx.stroke()}
}
new ResizeObserver(drawBase).observe(canvas);theme();requestAnimationFrame(paint);
update();connect()
