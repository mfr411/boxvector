// IP > Addresses: all addresses of the system, add/remove through the shared interface edit flow.
(function(){
var tb=document.querySelector('#adt tbody'),q=document.getElementById('adq'),f=document.getElementById('adf'),cn=document.getElementById('adn'),
    add=document.getElementById('adadd'),bar=document.getElementById('adtb'),rm=document.getElementById('ad-rm'),
    bn=document.getElementById('ifbn'),bt=document.getElementById('ifbt'),csrf=(document.querySelector('input[name=csrf]')||{}).value||'',
    rows=[],sel=null,can=false,pend=null,dl=0;
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function open(path,title){if(window.bvOpen)window.bvOpen(path,title,path.split('?')[0])}
function build(L){var o=[];L.forEach(function(x){(x.v4||[]).forEach(function(a){o.push({a:a,n:x.n,fam:'4',up:x.up})});(x.v6||[]).forEach(function(a){o.push({a:a,n:x.n,fam:'6',up:x.up})})});return o}
function draw(){
  var w=q.value.trim().toLowerCase(),fm=f.value,h='',c=0;
  rows.forEach(function(r){
    if(fm&&r.fam!==fm)return;if(w&&(r.a+' '+r.n).toLowerCase().indexOf(w)<0)return;c++;
    h+='<tr data-a="'+esc(r.a)+'" data-n="'+esc(r.n)+'" class="'+(r.up?'':'dis')+(sel&&sel.a===r.a&&sel.n===r.n?' sel':'')+'"><td class="nm mono">'+esc(r.a)+'</td><td>'+esc(r.n)+'</td><td>IPv'+r.fam+'</td><td>'+(r.up?'running':'down')+'</td></tr>'});
  tb.innerHTML=h||'<tr><td colspan="4" class="s">No addresses.</td></tr>';cn.textContent=c+' items';rm.disabled=!(sel&&can);
}
function load(){fetch('/api/ifaces',{cache:'no-store',credentials:'same-origin'}).then(function(r){return r.json()}).then(function(j){rows=build(j.ifaces||j||[]);draw()}).catch(function(){})}
function post(op){return fetch('/api/ifconfirm',{method:'POST',credentials:'same-origin',body:new URLSearchParams({op:op,csrf:csrf})}).then(function(r){return r.json()})}
function status(){fetch('/api/ifstatus',{cache:'no-store',credentials:'same-origin'}).then(function(r){return r.json()}).then(function(s){
  can=!!(s.helper&&s.can&&s.ifupdown2);add.hidden=!can;bar.hidden=!can;pend=s.pending||null;dl=pend?new Date(pend.deadline).getTime():0;ban();draw()}).catch(function(){})}
function ban(){if(!pend){bn.hidden=true;return}var left=Math.max(0,Math.round((dl-Date.now())/1000));bn.hidden=false;bt.textContent=pend.summary+' applied. Confirm within '+left+' s or it reverts automatically.'}
tb.addEventListener('click',function(e){var tr=e.target.closest('tr');if(!tr||!tr.dataset.a)return;sel={a:tr.dataset.a,n:tr.dataset.n};draw()});
add.addEventListener('click',function(e){e.preventDefault();e.stopImmediatePropagation();open('/ifaces/act?op=addaddr','add address')},true);
rm.onclick=function(){if(sel)open('/ifaces/act?op=deladdr&dev='+encodeURIComponent(sel.n)+'&addr='+encodeURIComponent(sel.a),'remove address · '+sel.n)};
document.getElementById('ifok').onclick=function(){post('confirm').then(function(r){if(r.error)alert(r.error);status()})};
document.getElementById('ifrv').onclick=function(){if(confirm('Revert the pending change now?'))post('revert').then(function(r){if(r.error)alert(r.error);status()})};
q.oninput=draw;f.onchange=draw;load();status();setInterval(load,3000);setInterval(status,3000);setInterval(ban,1000);
})();
