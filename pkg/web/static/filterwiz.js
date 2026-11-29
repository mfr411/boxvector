// Filter wizard: build rule lines from the fields, ask the server to compile them, and show the
// BIRD per field next to its rule.
(function(){
var rules=document.getElementById('wzr'),bird=document.getElementById('wzb'),err=document.getElementById('wze'),
    inv=document.querySelector('.wf [data-rule="invert"] input'),timer=null,last='';
document.querySelectorAll('.wzt button').forEach(function(b){b.onclick=function(){
  document.querySelectorAll('.wzt button').forEach(function(x){x.classList.toggle('on',x===b)});
  document.querySelectorAll('.wzp').forEach(function(p){p.hidden=p.dataset.p!==b.dataset.t})}});
document.querySelector('.wzt button').classList.add('on');
function lines(){
  var o=[];
  document.querySelectorAll('.wf').forEach(function(f){
    var v=f.querySelector('input').value.trim(),r=f.dataset.rule;
    f.querySelector('.wr').hidden=f.querySelector('.wb').hidden=true;
    if(!v)return;
    if(r==='invert'){o.push({key:f.dataset.key,line:'invert'});return}
    if(!r)return;
    var line=r.replace('<value>',v);
    o.push({key:f.dataset.key,line:line});
    f.querySelector('.wr').hidden=false;f.querySelector('.wr').textContent=line;
  });
  return o;
}
function compile(L){
  var body=JSON.stringify({rules:L.map(function(x){return x.line}).join('\n'),dir:(document.querySelector('[data-dir]')||{dataset:{}}).dataset.dir||'import'});
  fetch('/peers/wizard',{method:'POST',headers:{'content-type':'application/json','X-CSRF':(document.querySelector('input[name=csrf]')||{value:''}).value},credentials:'same-origin',body:body})
    .then(function(r){return r.json()}).then(function(j){
      if(j.error){err.hidden=false;err.textContent=j.error;bird.textContent='(compile failed)';return}
      err.hidden=true;bird.textContent=j.bird||'(no BIRD, nothing to change)';
      (j.lines||[]).forEach(function(b,i){
        if(!L[i])return;
        var f=document.querySelector('.wf[data-key="'+L[i].key+'"]');if(!f)return;
        if(b){f.querySelector('.wb').hidden=false;f.querySelector('.wb').textContent=b}
      });
    }).catch(function(){err.hidden=false;err.textContent='request failed'});
}
function run(){var L=lines();rules.value=L.map(function(x){return x.line}).join('\n');var s=rules.value;if(s!==last){last=s;if(!L.length){bird.textContent='(no rules yet)';err.hidden=true}else compile(L)}}
document.querySelectorAll('.wv').forEach(function(i){i.oninput=function(){clearTimeout(timer);timer=setTimeout(run,250)}});
document.getElementById('wzu').onclick=function(){
  var u='/peers/new?imp_rules='+encodeURIComponent(rules.value);
  var a=document.querySelector('.wf[data-key="w_oras"] input');
  if(a&&a.value.trim())u+='&asn='+encodeURIComponent(a.value.trim());
  location.href=u};
document.getElementById('wzc').onclick=function(){
  navigator.clipboard.writeText(rules.value).then(function(){var b=document.getElementById('wzc');b.textContent='Copied';setTimeout(function(){b.textContent='Copy rules'},1200)})};
})();
