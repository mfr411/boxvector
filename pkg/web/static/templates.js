// Templates: expand a row to see the YAML of that template, straight from the config file.
(function(){
document.querySelectorAll('tr.tpr').forEach(function(tr){
  tr.querySelector('.tpv').onclick=function(){var d=tr.nextElementSibling,o=d.hidden;d.hidden=!o;this.textContent=o?'Hide':'View'};
});
})();
