// Cifras del repositorio: estrellas, forks y personas observando.
//
// En producción se leen de `assets/stats.json`, que el despliegue de GitHub
// Pages regenera cada 30 minutos. Así el sitio no depende del límite de 60
// peticiones por hora y por IP de la API pública, que con un visitante detrás de
// una IP compartida se agotaría enseguida.
//
// Si el archivo no existe (por ejemplo al abrir el HTML en local), se consulta la
// API una vez como respaldo. Las cifras se refrescan cada 5 minutos y al volver
// a la pestaña, sin recargar la página.
(function () {
  "use strict";

  var REPO = "xic17/akena-watch";
  var REFRESCO = 5 * 60 * 1000;

  var nodoActualizado = document.getElementById("gh-updated");
  var actualizado = null;

  function pintar(datos) {
    var valores = {
      stars: datos.stars,
      forks: datos.forks,
      watchers: datos.watchers,
    };
    for (var clave in valores) {
      if (typeof valores[clave] !== "number") continue;
      var el = document.querySelector('[data-gh="' + clave + '"]');
      if (el) el.textContent = new Intl.NumberFormat("es").format(valores[clave]);
    }
    if (datos.updated_at) {
      var t = new Date(datos.updated_at);
      if (!isNaN(t)) {
        actualizado = t;
        marcarCuando();
      }
    }
  }

  function marcarCuando() {
    if (!nodoActualizado || !actualizado) return;
    var minutos = Math.round((Date.now() - actualizado.getTime()) / 60000);
    var texto = minutos <= 1 ? "ahora mismo" : "hace " + minutos + " min";
    nodoActualizado.textContent = "Cifras actualizadas " + texto;
  }

  function pedir(url, opciones) {
    return fetch(url, opciones)
      .then(function (r) {
        return r.ok ? r.json() : null;
      })
      .catch(function () {
        return null;
      });
  }

  function desdeAPI() {
    return pedir("https://api.github.com/repos/" + REPO, {
      headers: { Accept: "application/vnd.github+json" },
    }).then(function (d) {
      if (!d) return null;
      return {
        stars: d.stargazers_count,
        forks: d.forks_count,
        watchers: d.subscribers_count,
        updated_at: new Date().toISOString(),
      };
    });
  }

  function cargar() {
    // El `?t=` evita que el navegador o el CDN devuelvan una copia vieja del JSON.
    pedir("assets/stats.json?t=" + Date.now(), { cache: "no-store" }).then(function (d) {
      if (d && typeof d.stars === "number") {
        pintar(d);
        return;
      }
      desdeAPI().then(function (r) {
        if (r) pintar(r);
      });
    });
  }

  cargar();
  setInterval(cargar, REFRESCO);
  setInterval(marcarCuando, 60 * 1000);
  document.addEventListener("visibilitychange", function () {
    if (!document.hidden) cargar();
  });
})();
