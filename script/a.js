!function(w,d,l,n){var s=d.currentScript,D=s.dataset.domain||l.hostname,E=s.src.replace(/[^/]*$/,"")+"api/e",P,R=d.referrer,h=history,p=h.pushState;
if(/^(localhost|127\.|\[::1\])/.test(l.hostname)||l.protocol=="file:"||n.doNotTrack=="1"||n.globalPrivacyControl)return;
function t(){if(l.href==P)return;var b=JSON.stringify({d:D,u:l.href,r:R,w:w.innerWidth});n.sendBeacon?n.sendBeacon(E,b):fetch(E,{method:"POST",body:b,keepalive:!0});P=R=l.href}
h.pushState=function(){p.apply(h,arguments);t()};w.addEventListener("popstate",t);w.fa=function(){};t()}(window,document,location,navigator);
