(()=>{
const dialog=document.createElement('dialog')
dialog.id='pair'
const fields=`<div class="plan-grid">
<label>流量额度<input name="gb" type="number" min="0" max="10000000" step="any" placeholder="不设上限"></label>
<label>额度单位<select name="unit"><option>GB</option><option>GiB</option><option>TB</option><option>TiB</option></select></label>
<label>流量计费方式<select name="mode"><option value="both">双向合计</option><option value="out">只算上传</option><option value="in">只算下载</option></select></label>
<label>每月重置日<input name="day" type="number" min="1" max="31" value="1" required></label>
<label>带宽上限（Mbps）<input name="ceiling" type="number" min="1" max="1000000" placeholder="不设上限"></label>
<label>合约到期日<input name="expiry" type="date" min="2000-01-01" max="2199-12-31"></label>
</div><p>套餐信息和到期日默认保密。仅在服务端同时允许公开该节点和用量后展示。账期按 UTC+8 统计，短月在月末重置。</p>`
dialog.innerHTML=`<div class="pair-head"><div><small>NAIWA　/　AGENT</small><h2>安全接入节点</h2></div><button type="button" id="pair-close" aria-label="关闭">×</button></div>
<details class="plan-box" id="plan-edit"><summary>管理已有节点的套餐与到期日</summary><form id="plan-form"><select id="plan-node" aria-label="选择已有节点" required></select><fieldset id="plan-fields" hidden>${fields}<button type="submit" class="pair-primary">保存套餐</button></fieldset><p role="status" id="plan-feedback"></p></form></details><form id="pair-form">
<div class="pair-os"><button type="button" data-os="linux">Linux</button><button type="button" data-os="windows">Windows</button><button type="button" data-os="docker">Docker</button></div>
<p id="pair-help"></p>
<label>公开名称（选填）<input name="label" placeholder="默认按国家、州或省、序号命名" maxlength="48" autocomplete="off"></label>
<label class="capacity">标称带宽（选填，Mbps）<input type="number" min="1" max="1000000" step="1" list="pair-speeds" name="mbps" placeholder="留空不填，或输入 2500 表示 2.5 Gbps"></label>
<datalist id="pair-speeds"><option value="100"></option><option value="500"></option><option value="1000">1 Gbps</option><option value="2000">2 Gbps</option><option value="2500">2.5 Gbps</option><option value="5000">5 Gbps</option><option value="10000">10 Gbps</option></datalist>
<p>新节点默认不公开。列入公开清单且未对游客隐藏时，可展示名称、地区、运营商、带宽、ASN、CPU 和实时指标。请勿输入私密信息。</p>
<details class="plan-box"><summary>新节点套餐与到期日（选填）</summary>${fields}</details><button class="pair-primary" id="pair-create">生成一次性安装命令</button></form>
<div id="pair-output" hidden><p>只给一台机器使用，10 分钟后失效。请在目标机器上运行，勿转发或截图。</p><textarea readonly spellcheck="false" aria-label="安装命令"></textarea><button id="pair-copy" class="pair-primary">复制命令</button></div>
<p id="pair-msg" role="status"></p>
<details class="plan-box"><summary>升级已有 Linux 探针</summary><p>在已接入的 Linux 主机执行，保留节点身份和套餐，无需重新配对。仅适用于原版 systemd 或 Alpine OpenRC 服务，Docker 请更新镜像。</p><textarea id="upgrade-command" readonly aria-label="Linux 探针升级命令" spellcheck="false"></textarea><button id="upgrade-copy" type="button" class="pair-primary">复制升级命令</button></details>
<div class="pair-head"><h3>接入记录</h3><button id="pair-refresh">刷新</button></div>
<div id="pair-rows"></div><p>撤销会立即停用该凭据，保留历史记录。如需删除节点，请先撤销再在服务器列表删除。</p>`
document.body.append(dialog)
const $=q=>dialog.querySelector(q),cmd=$('textarea'),notice=s=>$('#pair-msg').textContent=s
const upgradeHash='@upgrade-sha256@'
const upgradeText=$('#upgrade-command')
upgradeText.value=`(set -eu; umask 077; f=$(mktemp); trap 'rm -f "$f"' EXIT; curl -q --proto '=https' --tlsv1.2 -fsS --max-time 60 'https://monitor.example.com/probe/files/upgrade.sh' -o "$f"; echo '${upgradeHash}  '"$f" | sha256sum -c -; if [ "$(id -u)" = 0 ]; then sh "$f"; elif command -v doas >/dev/null; then doas sh "$f"; else sudo sh "$f"; fi)`
$('#upgrade-copy').onclick=async()=>{try{await navigator.clipboard.writeText(upgradeText.value);$('#upgrade-copy').textContent='已复制'}catch{upgradeText.select();$('#upgrade-copy').textContent='请手动复制'}}
let os='linux',until=0,activeID='',timer
function clear(){cmd.value='';$('#pair-output').hidden=true;activeID='';until=0}
function choose(k){
 os=k;clear();notice('')
 for(const b of dialog.querySelectorAll('[data-os]'))b.classList.toggle('chosen',b.dataset.os===k)
 $('#pair-help').textContent={linux:'支持 Alpine OpenRC 和 systemd 247+。需 curl、CA 证书和 sha256sum，请使用 root、sudo 或 doas。',windows:'使用管理员 PowerShell。服务以 LocalService 运行。',docker:'在 Linux Docker 主机上执行。采用桥接网络，显示容器流量，不代表整台宿主机。'}[k]+' 支持 AMD64 和 ARM64。'
}
async function request(action,data={}){
 const r=await fetch('/dashboard/naiwa/'+action,{method:'POST',headers:{'Content-Type':'application/json','X-Naiwa':'1'},body:JSON.stringify(data),redirect:'error',cache:'no-store'})
 if(!r.ok)throw Error('操作未完成，请确认管理员登录状态并刷新。')
 return r.json()
}
const edit=$('#plan-form'),select=$('#plan-node'),feedback=$('#plan-feedback')
let catalog=[],session=0
function readPlan(form){
 const {gb,unit,mode,day,ceiling,expiry}=form.elements
 return {gb:Number(gb.value),unit:unit.value,mode:mode.value,day:Number(day.value),ceiling:Number(ceiling.value),expiry:expiry.value}
}
function fillPlan(){
 const item=catalog.find(x=>x.ID===Number(select.value))
 $('#plan-fields').hidden=!item
 feedback.textContent=''
 if(!item)return
 const p=item.Plan||{}
 const values={gb:p.gb||'',unit:p.unit||'GB',mode:p.mode||'both',day:p.day||1,ceiling:p.ceiling||'',expiry:p.expiry||''}
 for(const [key,value] of Object.entries(values))edit.elements[key].value=value
}
select.onchange=fillPlan
async function loadPlans(){
 const token=++session
 select.replaceChildren(new Option('正在加载…',''));select.disabled=true
 catalog=[];fillPlan()
 try{
 const items=await request('plans')
 if(token!==session)return
 catalog=items
 select.replaceChildren(new Option(items.length?'请选择节点':'暂无节点',''),...items.map(x=>new Option(x.Name+' · #'+x.ID,x.ID)))
 select.disabled=!items.length
 }catch{if(token===session)select.replaceChildren(new Option('读取失败，请重新打开',''))}
}
edit.onsubmit=async e=>{
 e.preventDefault()
 if(!select.value)return
 const token=session,server=Number(select.value),contract=readPlan(edit)
 $('#plan-fields').disabled=select.disabled=true;feedback.textContent='保存中…'
 try{
 if(await request('plans',{server,contract})!==true)throw Error('未保存，请重试。')
 if(token!==session)return
 catalog.find(x=>x.ID===server).Plan=contract
 feedback.textContent='已保存。仅对已开启用量公开的节点更新看板。'
 }catch(err){if(token===session)feedback.textContent=err.message}
 finally{if(token===session)$('#plan-fields').disabled=select.disabled=false}
}
function command({code,digest},kind){
 if(![code,digest].every(x=>/^[0-9a-f]{64}$/.test(x)))throw Error('命令校验失败')
 const url='https://monitor.example.com/probe/files/install.'
 if(kind==='windows')return `& { $ErrorActionPreference='Stop'; $tmp=New-TemporaryFile; try { Invoke-WebRequest -UseBasicParsing -MaximumRedirection 0 -Uri '${url}ps1' -OutFile $tmp.FullName; $buf=[IO.File]::ReadAllBytes($tmp.FullName); if ([BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash($buf)).Replace('-','') -ne '${digest}') {throw 'Checksum mismatch'}; & ([scriptblock]::Create([Text.Encoding]::UTF8.GetString($buf))) -Code '${code}' } finally {Remove-Item -LiteralPath $tmp.FullName -Force} }`
 return `(set -eu; umask 077; f=$(mktemp); trap 'rm -f "$f"' EXIT; curl -q --proto '=https' --tlsv1.2 -fsS --max-time 60 '${url}sh' -o "$f"; echo '${digest}  '"$f" | sha256sum -c -; if [ "$(id -u)" = 0 ]; then printf '%s' '${code}' | sh "$f" ${kind}; elif command -v doas >/dev/null; then printf '%s' '${code}' | doas sh "$f" ${kind}; else printf '%s' '${code}' | sudo sh "$f" ${kind}; fi)`
}
async function list(){
 try{
 const rows=await request('list')
 const box=$('#pair-rows');box.replaceChildren()
 if(!rows.length)box.textContent='暂未生成安装命令'
 if(activeID&&!rows.some(r=>r.ID===activeID&&!r.Active)){clear();notice('命令已使用或已失效。')}
 for(const r of rows.sort((a,b)=>b.Created-a.Created)){
 const el=document.createElement('div'),span=document.createElement('span'),status=document.createElement('small'),btn=document.createElement('button')
 el.className='pair-row';span.textContent=r.Label
 status.textContent=r.Kind+' · '+(r.Active?(r.Last?(Date.now()/1000-r.Last<30?'上报中':'暂停上报'):'等待上报'):'待安装')+' · '+r.ID.slice(0,8)
 span.append(status);btn.textContent='撤销';btn.type='button'
 btn.onclick=async()=>{if(!confirm('确认撤销「'+r.Label+'」的接入权限？此操作不可恢复。'))return
 try{await request('revoke',{id:r.ID});if(r.ID===activeID)clear();notice('已撤销');await list()}catch(e){notice(e.message)}}
 el.append(span,btn);box.append(el)
 }
 }catch(e){notice('无法读取记录，请确认已登录管理员账户。')}
}
$('#pair-form').onsubmit=async e=>{
 e.preventDefault();const label=$('#pair-form [name=label]').value.trim();const mbps=Number($('[name=mbps]').value)
 if(label&&(!/^[\p{L}\p{N} _·()（）\[\]／/—-]{1,48}$/u.test(label)||/\d{1,3}[ _/-]\d{1,3}[ _/-]\d{1,3}[ _/-]\d{1,3}|\d{8,}/.test(label)))return notice('请用文字、数字、空格和间隔号，勿填写地址。')
 const kind=os;$('#pair-create').disabled=true;notice('')
 try{const data=await request('issue',{label,publicName:label,kind,auto:true,mbps,contract:readPlan($('#pair-form'))})
 if(!dialog.open||os!==kind){await request('revoke',{id:data.id});return}
 cmd.value=command(data,kind);activeID=data.id;until=Date.now()+600000
 $('#pair-output').hidden=false;$('#pair-copy').textContent='复制命令';await list()
 }catch(e){notice(e.message)}finally{$('#pair-create').disabled=false}
}
$('#pair-copy').onclick=async()=>{try{await navigator.clipboard.writeText(cmd.value);$('#pair-copy').textContent='已复制'}catch{cmd.select();notice('请手动复制选中的命令。')}}
$('#pair-refresh').onclick=list
$('#pair-close').onclick=()=>dialog.close()
dialog.onclose=()=>{session++;catalog=[];edit.reset();select.replaceChildren();$("#plan-fields").disabled=false;for(const el of dialog.querySelectorAll("details"))el.open=false;clearInterval(timer);clear();$('#pair-form').reset();$('#pair-rows').replaceChildren()}
for(const b of dialog.querySelectorAll('[data-os]'))b.onclick=()=>choose(b.dataset.os)
function open(){$('#upgrade-copy').textContent='复制升级命令';choose('linux');dialog.showModal();loadPlans();list();timer=setInterval(()=>{if(until&&Date.now()>until)clear();if(!document.hidden)list()},8000)}
function decorate(){
 for(const e of document.querySelectorAll('label,[role=menuitem],[role=option],#root button,#root a')){
  if(/^(动态域名解析|动态域名|启用 DDNS|启用DDNS|DDNS|Dynamic DNS|内网穿透|內網穿透|NAT|NAT Member Domains|成员可用的内网穿透域名)$/i.test(e.textContent.trim())){
   const item=e.closest('li')||(e.matches('label')?e.parentElement:e)
   item.setAttribute('data-naiwa-hidden','')
  }
 }
 for(const header of document.querySelectorAll('#root th')){
 if(!/ddns|动态域名/i.test(header.textContent))continue
 const table=header.closest('table')
 for(const row of table.rows)row.cells[header.cellIndex]?.setAttribute('data-naiwa-hidden','')
 }
 if(!/^\/dashboard\/?$/.test(location.pathname))return
 const btn=document.querySelector('#root h1 + div button:has(.lucide-copy)')
 if(!btn||btn.parentElement.querySelector('[data-pair]'))return
 btn.setAttribute('data-naiwa-hidden','')
 const launch=document.createElement('button')
 launch.type='button';launch.dataset.pair='';launch.textContent='＋ 安全接入'
 launch.onclick=()=>open()
 btn.parentElement.appendChild(launch)
}
new MutationObserver(decorate).observe(document.body,{subtree:true,childList:true})
decorate()
})()
