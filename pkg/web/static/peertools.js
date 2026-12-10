// Toolbar of the Peers page: Remove / Enable / Disable / Comment act on the selected row (all go through
// the review dialog, nothing is applied without Apply); Filter opens a WinBox-style filter bar.
(function(){
var tb=document.querySelector('#peers tbody');if(!tb)return;
var $=function(i){return document.getElementById(i)},rm=$('tb-rm'),rn=$('tb-rn'),en=$('tb-en'),di=$('tb-dis'),cm=$('tb-cm'),fl=$('tb-fl')||$('pfl'),pf=$('pfl'),bar=$('fbar'),rows=$('frows');
function cur(){return tb.querySelector('tr.sel')}
function sync(){var r=cur(),on=r&&r.dataset.nm,off=r&&r.dataset.off==='1';
  rm.disabled=!on;if(rn)rn.disabled=!on;cm.disabled=!on;en.disabled=!on||!off;di.disabled=!on||off}
tb.addEventListener('click',function(){setTimeout(sync,0)});sync();
function nm(){var r=cur();return r?r.dataset.nm:''}
rm.onclick=function(){if(nm()&&window.bvDeletePeer)window.bvDeletePeer(nm())};
en.onclick=function(){if(nm()&&window.bvTogglePeer)window.bvTogglePeer(nm(),'enable')};
di.onclick=function(){if(nm()&&window.bvTogglePeer)window.bvTogglePeer(nm(),'disable')};
if(rn)rn.onclick=function(){if(nm()&&window.bvRenamePeer)window.bvRenamePeer(nm())};
cm.onclick=function(){if(nm()&&window.bvCommentPeer)window.bvCommentPeer(nm())};
// ---- filter bar ----
var F=[['Name','nm'],['Neighbor','nb'],['AS','as'],['State','st'],['Comment','desc']],O=[['contains','c'],['does not contain','n'],['is','i'],['is not','x']];
function opt(a){return a.map(function(o){return '<option value="'+o[1]+'">'+o[0]+'</option>'}).join('')}
function add(){var d=document.createElement('div');d.className='frow';
  d.innerHTML='<select class="ff">'+opt(F)+'</select><select class="fo">'+opt(O)+'</select><input class="fv" type="text" autocomplete="off" aria-label="Filter value"><button type="button" class="ib fp" title="Add condition">+</button><button type="button" class="ib fm" title="Remove condition">−</button>';
  d.querySelector('.fp').onclick=add;d.querySelector('.fm').onclick=function(){if(rows.children.length>1)d.remove();else d.querySelector('.fv').value='';run()};
  d.querySelector('.fv').addEventListener('keydown',function(e){if(e.key==='Enter'){e.preventDefault();run()}});
  rows.appendChild(d);d.querySelector('.fv').focus()}
function hit(r,f,o,v){var s=String(r.dataset[f]||'').toLowerCase();v=v.toLowerCase();
  return o==='c'?s.indexOf(v)>=0:o==='n'?s.indexOf(v)<0:o==='i'?s===v:s!==v}
function run(){var cs=[].map.call(rows.children,function(d){return[d.querySelector('.ff').value,d.querySelector('.fo').value,d.querySelector('.fv').value.trim()]}).filter(function(c){return c[2]!==''}),n=0,t=0;
  [].forEach.call(tb.rows,function(r){if(!r.dataset.n)return;t++;var ok=cs.every(function(c){return hit(r,c[0],c[1],c[2])});r.dataset.fx=ok?'':'1';n++});
  document.dispatchEvent(new Event('bvrefilter'))}
// peers.js hides rows by its own Find box; combine both by re-hiding rows we filtered out
function show(on){bar.hidden=!on;[$('tb-fl'),pf].forEach(function(b){if(b){b.setAttribute('aria-pressed',on?'true':'false');b.classList.toggle('on',on)}});if(on&&!rows.children.length)add()}
[$('tb-fl'),pf].forEach(function(b){if(b)b.onclick=function(){show(bar.hidden)}});
$('fgo').onclick=run;
$('fclr').onclick=function(){rows.innerHTML='';add();[].forEach.call(tb.rows,function(r){delete r.dataset.fx});document.dispatchEvent(new Event('bvrefilter'))};
})();
