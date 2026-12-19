(()=>{
function refresh(){
 const login=!!document.querySelector('#root form input[type=password]')&&location.pathname.includes('/login')
 document.documentElement.classList.toggle('signin',login)
 const title='奶娃探针 · '+(login?'管理员登录':document.querySelector('#root h1')?.innerText||'管理中心')
 if(document.title!==title)document.title=title
 for(const a of document.querySelectorAll('header nav a:has(img[src*="logo"])')){
  for(const n of a.childNodes)if(n.nodeType===3&&n.nodeValue.trim()&&n.nodeValue!=='奶娃探针')n.nodeValue='奶娃探针'
  a.setAttribute('aria-label','奶娃探针')
 }
 const footer=document.querySelector('#root footer')
 if(footer)for(const n of footer.childNodes)if(n.nodeType===3&&n.nodeValue.includes('哪吒监控'))n.nodeValue=n.nodeValue.replace('哪吒监控','奶娃探针 · Powered by Nezha')
 if(login){
 const form=document.querySelector('form')
 if(!document.querySelector('.welcome')){
 const hero=document.createElement('aside');hero.className='welcome'
 hero.innerHTML='<small>NAIWA &nbsp; / &nbsp; MONITOR</small><h1>奶娃探针</h1><p>私有节点监控中心</p>'
 form.parentElement.prepend(hero)
 }
 const fields=form.querySelectorAll('input')
 for(const field of fields)field.placeholder=field.type==='password'?'请输入密码':'请输入用户名'
 }
}
let queued=false
new MutationObserver(()=>{if(!queued){queued=true;requestAnimationFrame(()=>{queued=false;refresh()})}}).observe(document.documentElement,{subtree:true,childList:true,characterData:true})
refresh()
})()
