// Hebt im Inhaltsverzeichnis des Benutzerhandbuchs den sichtbaren Abschnitt hervor.
// Eigene Datei statt Inline-Skript: die CSP (script-src 'self') blockt Inline-Code.
(function(){
    var links = Array.prototype.slice.call(document.querySelectorAll('.toc a'));
    var map = {};
    links.forEach(function(a){ map[a.getAttribute('href').slice(1)] = a; });
    var sections = Array.prototype.slice.call(document.querySelectorAll('main section[id]'));
    if(!('IntersectionObserver' in window)) return;
    var obs = new IntersectionObserver(function(entries){
      entries.forEach(function(e){
        if(e.isIntersecting){
          links.forEach(function(l){ l.classList.remove('active'); });
          if(map[e.target.id]) map[e.target.id].classList.add('active');
        }
      });
    }, {rootMargin:'-20% 0px -70% 0px', threshold:0});
    sections.forEach(function(s){ obs.observe(s); });
  })();
