(function(){
var prev={},hist={},data=[],sel='',tb=document.querySelector('#ift tbody'),q=document.getElementById('ifq'),f=document.getElementById('iff'),cn=document.getElementById('ifn'),ov=document.getElementById('ov'),dlg=document.getElementById('dlg'),win=document.getElementById('win');
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function bps(n){var u=['bps','kbps','Mbps','Gbps','Tbps'],i=0;while(n>=1000&&i<4){n/=1000;i++}
  var v=i?(n>=100?n.toFixed(0):n>=10?n.toFixed(1):n.toFixed(2)):String(Math.round(n));
  return '<span class="bv">'+v+'</span><span class="bu">'+u[i]+'</span>'}
function pps(n){return n>=1e6?(n/1e6).toFixed(1)+' M':n>=1e3?(n/1e3).toFixed(1)+' k':String(n)}
function spd(m){return !m?'-':m>=1000?(m/1000)+' Gbps':m+' Mbps'}
var ICB='<svg viewBox="0 0 16 16"><path d="M8 4v4M3.5 12V8h9v4" fill="none" stroke="#6b7280" stroke-width="1.3"/><rect x="5.5" y="1.5" width="5" height="3" fill="#6b7280"/><rect x="1.5" y="11" width="4" height="3" fill="#6b7280"/><rect x="10.5" y="11" width="4" height="3" fill="#6b7280"/></svg>',
ICX='<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="5.5" fill="none" stroke="#6b7280" stroke-width="1.4"/><circle cx="8" cy="8" r="1.8" fill="#6b7280"/></svg>',
ICV='<svg viewBox="0 0 16 16"><rect x="1.5" y="2.5" width="13" height="11" rx="1.6" fill="#e8eefc" stroke="#2a5fd6" stroke-width="1.2"/><path d="M4.2 5.5 6 10.5 7.8 5.5M9.4 10.5V5.5h2.1" fill="none" stroke="#2a5fd6" stroke-width="1.3" stroke-linejoin="round"/></svg>';
function ice(up){return '<svg viewBox="0 0 16 16"><rect x="2" y="3.5" width="12" height="8" rx="1.2" fill="'+(up?'#2f9e44':'#9aa0ab')+'"/><rect x="4" y="5.3" width="8" height="3.2" fill="#1f2a22"/><path d="M5 11.5v2.5M8 11.5v2.5M11 11.5v2.5" stroke="'+(up?'#d9a400':'#b7bcc6')+'" stroke-width="1.4"/></svg>'}
function ico(x){return x.type==='VLAN'?ICV:x.type==='Bridge'?ICB:x.type==='Ethernet'?ice(x.up):ICX}
// bridge members sit under their master, like WinBox
function vid(n){var m=/\.(\d+)$/.exec(n);return m?+m[1]:-1}
function group(L){var names={},o=[],seen={};L.forEach(function(x){names[x.n]=1});
  function kids(p){return L.filter(function(c){return c.master===p}).sort(function(a,b){var d=vid(a.n)-vid(b.n);return d||window.bvSortCmp(a.n,b.n)})}
  function walk(x,d){if(seen[x.n])return;seen[x.n]=1;x.depth=d;o.push(x);kids(x.n).forEach(function(c){walk(c,d+1)})}
  L.filter(function(x){return !x.master||!names[x.master]}).forEach(function(x){walk(x,0)});
  L.forEach(function(x){if(!seen[x.n])walk(x,0)});return o}
function state(x){return x.up?'running':x.dis?'disabled':'no carrier'}
function draw(){
  var k=q.value.toLowerCase(),m=f.value,n=0,h='';
  var sd=window.bvSortState&&window.bvSortState('ift'),src=data.slice();if(sd)src.sort(function(a,b){var r=window.bvSortCmp(a.n,b.n);return sd==='d'?-r:r});
  group(src).forEach(function(x){
    if(m==='up'&&!x.up||m==='down'&&x.up)return;
    if(k&&(x.n+' '+x.type+' '+x.mac+' '+x.drv+' '+x.v4.join(' ')+' '+x.v6.join(' ')).toLowerCase().indexOf(k)<0)return;
    n++;var r=x.r||{tx:0,rx:0,txp:0,rxp:0};
    h+='<tr data-n="'+esc(x.n)+'" class="'+(x.up?'':'dis')+(x.n===sel?' sel':'')+'"><td class="fl">'+(x.dis?'X':x.up?'R':'')+'</td><td class="nm'+(x.depth?' sub':'')+(x.depth>1?' d'+Math.min(x.depth,6):'')+'"><span class="ei">'+ico(x)+'</span>'+esc(x.n)+'</td><td>'+esc(x.type)+'</td><td class="n">'+x.mtu+'</td><td>'+esc(x.drv)+'</td><td class="n">'+spd(x.spd)+'</td><td class="mac">'+esc(x.mac)+'</td></tr>';
  });
  tb.innerHTML=h;cn.textContent=n+' items';
}
function card(x){var st=state(x),c=x.up?'ok':x.dis?'off':'warn';
  function kv(a){return '<span class="k">'+a[0]+'</span><span class="v'+(a[2]?' mono':'')+'">'+esc(a[1])+'</span>'}
  var id=[['Type',x.type],['Driver',x.drv||'-'],['Speed',spd(x.spd)],['MTU',x.mtu],['MAC address',x.mac||'-',1],['Master',x.master||'-']].map(kv).join('');
  var ad=[['IPv4',x.v4.join('\n')||'-',1],['IPv6',x.v6.join('\n')||'-',1]].map(kv).join('');
  var ct=[['Rx bytes',fmtB(x.rx)],['Tx bytes',fmtB(x.tx)],['Rx packets',x.rxk],['Tx packets',x.txk],['Rx err / drop',x.rxe+' / '+x.rxd],['Tx err / drop',x.txe+' / '+x.txd]].map(kv).join('');
  return '<div class="ifs"><span class="dot '+c+'"></span><b>'+esc(x.n)+'</b><span class="pill '+c+'">'+st+'</span></div><div class="ifcards"><div class="ifcard"><h4>Identity</h4><div class="ifg">'+id+'</div></div><div class="ifcard"><h4>Addresses</h4><div class="ifg">'+ad+'</div></div><div class="ifcard"><h4>Counters</h4><div class="ifg">'+ct+'</div></div></div>'}
function fmtB(n){var u=['B','KB','MB','GB','TB','PB'],i=0;while(n>=1024&&i<5){n/=1024;i++}return (i?n.toFixed(n>=100?0:n>=10?1:2):n)+' '+u[i]}
function ipl(x){var fl=[];if(!x.dis)fl.push('UP');if(x.up)fl.push('LOWER_UP');else fl.push('NO-CARRIER');
  var o=x.n+': <'+fl.join(',')+'> mtu '+x.mtu+(x.master?' master '+x.master:'')+'\n    link/'+(x.type==='Loopback'?'loopback':'ether')+' '+x.mac+'\n';
  x.v4.forEach(function(a){o+='    inet '+a+'\n'});x.v6.forEach(function(a){o+='    inet6 '+a+'\n'});
  o+='    RX: bytes '+x.rx+'  packets '+x.rxk+'  errors '+x.rxe+'  dropped '+x.rxd+'\n    TX: bytes '+x.tx+'  packets '+x.txk+'  errors '+x.txe+'  dropped '+x.txd+'\n';return o}
var graphUp=null;
function graph(x){var W=560,H=150,P=34,hs=hist[x.n]||[];
  if(hs.length<2)return '<div class="gwait">Collecting samples... (one every 2 seconds)</div>';
  var mx=1;hs.forEach(function(p){mx=Math.max(mx,p.tx,p.rx)});
  var u=mx>=1e9?[1e9,'Gbps']:mx>=1e6?[1e6,'Mbps']:mx>=1e3?[1e3,'kbps']:[1,'bps'];
  var top=mx/u[0],nice=top<=1?1:top<=2?2:top<=5?5:top<=10?10:top<=20?20:top<=50?50:top<=100?100:top<=200?200:top<=500?500:1000,M=nice*u[0],n=hs.length,w=W-P-6,h=H-18;
  function pts(k){return hs.map(function(p,i){return (P+(i/(n-1))*w).toFixed(1)+','+(4+h-(p[k]/M)*h).toFixed(1)}).join(' ')}
  function area(k){return 'M'+P+','+(4+h)+' L'+pts(k).split(' ').join(' L')+' L'+(P+w)+','+(4+h)+' Z'}
  var g='';for(var i=0;i<=4;i++){var y=4+h-(i/4)*h;g+='<line x1="'+P+'" x2="'+(P+w)+'" y1="'+y+'" y2="'+y+'" class="gl"/><text x="'+(P-4)+'" y="'+(y+3)+'" class="gt" text-anchor="end">'+(nice*i/4).toFixed(nice<4?1:0)+'</text>'}
  var last=hs[n-1];
  return '<svg viewBox="0 0 '+W+' '+H+'" class="gsv" preserveAspectRatio="none">'+g+'<path d="'+area('rx')+'" class="ga rx"/><path d="'+area('tx')+'" class="ga tx"/><polyline points="'+pts('rx')+'" class="gp rx"/><polyline points="'+pts('tx')+'" class="gp tx"/><text x="'+(P)+'" y="'+(H-3)+'" class="gt">'+Math.round((hs[n-1].t-hs[0].t)/1000)+' s ago</text><text x="'+(P+w)+'" y="'+(H-3)+'" class="gt" text-anchor="end">now</text></svg><div class="glg"><span><i class="rx"></i>Rx '+bps(last.rx)+'</span><span><i class="tx"></i>Tx '+bps(last.tx)+'</span><span class="u">scale '+nice+' '+u[1]+'</span></div>'}
function open_(n){var x=data.filter(function(d){return d.n===n})[0];if(!x)return;
  var tab=0;
  dlg.innerHTML='<div class="wt">Interface '+esc(x.n)+'<b id="dx">✕</b></div><div class="bd"><div class="bl"><div class="dtabs"><span class="on" id="t0">General</span><span id="t1">Traffic</span><span id="t2">ip link</span></div><div class="pn" id="pn"></div></div><div class="br"><button class="pb" id="dok">OK</button></div></div><div class="ds"><span id="dst"></span><span style="margin-left:auto">live from kernel · read-only</span></div>';
  ov.classList.add('on');win.classList.add('inactive');
  function paint(){var y=data.filter(function(d){return d.n===n})[0]||x;document.getElementById('dst').textContent=state(y);
    document.getElementById('pn').innerHTML=tab==0?card(y):tab==1?graph(y):'<pre class="mono">'+esc(ipl(y))+'</pre>'}
  function sel_(i){tab=i;[0,1,2].forEach(function(k){document.getElementById('t'+k).classList.toggle('on',k==i)});paint()}
  [0,1,2].forEach(function(k){document.getElementById('t'+k).onclick=function(){sel_(k)}});
  graphUp=function(){if(tab!==2)paint()};paint();
  document.getElementById('dx').onclick=document.getElementById('dok').onclick=close_}
function close_(){graphUp=null;ov.classList.remove('on');win.classList.remove('inactive')}
document.addEventListener('keydown',function(e){if(e.key==='Escape')close_()});
ov.addEventListener('mousedown',function(e){if(e.target===ov)close_()});
tb.addEventListener('click',function(e){var tr=e.target.closest('tr');if(!tr)return;sel=tr.dataset.n;[].forEach.call(tb.children,function(r){r.classList.toggle('sel',r===tr)})});
tb.addEventListener('dblclick',function(e){var tr=e.target.closest('tr');if(tr)open_(tr.dataset.n)});
function poll(){
  fetch('/api/ifaces',{cache:'no-store',credentials:'same-origin'}).then(function(r){if(r.status===401||r.redirected){location='/login';throw 0}return r.json()}).then(function(a){
    var now=Date.now();
    a.forEach(function(x){var p=prev[x.n],dt=p?(now-p.t)/1e3:0,d=function(a,b){return Math.max(0,a-b)};
      x.r=p&&dt>.2?{tx:d(x.tx,p.tx)*8/dt,rx:d(x.rx,p.rx)*8/dt,txp:Math.round(d(x.txk,p.txk)/dt),rxp:Math.round(d(x.rxk,p.rxk)/dt)}:{tx:0,rx:0,txp:0,rxp:0};
      prev[x.n]={t:now,tx:x.tx,rx:x.rx,txk:x.txk,rxk:x.rxk};
      var h=hist[x.n]=hist[x.n]||[];if(p&&dt>.2){h.push({t:now,tx:x.r.tx,rx:x.r.rx});if(h.length>90)h.shift()}});
    if(graphUp)graphUp();
    data=a;if(!ov.classList.contains('on'))draw();
  }).catch(function(){});
}
q.addEventListener('input',draw);f.addEventListener('change',draw);
window.bvRedraw=draw;
poll();setInterval(poll,2000);
})();
