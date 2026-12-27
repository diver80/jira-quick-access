// Jira Quick Access project site: theme switch, copy buttons, screenshot lightbox.
// Local only: no requests, no cookies; the theme choice stays in localStorage.
(function () {
  "use strict";

  function applyTheme(theme) {
    var t = theme === "light" ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", t);
    ["dark", "light"].forEach(function (name) {
      var b = document.getElementById("theme-" + name);
      if (!b) return;
      b.classList.toggle("active", t === name);
      b.setAttribute("aria-pressed", String(t === name));
    });
  }

  // Each language has a page of its own; the links also work without this script.
  ["en", "de"].forEach(function (lang) {
    var a = document.getElementById("btn-" + lang);
    if (a) a.addEventListener("click", function (e) { e.currentTarget.hash = location.hash; });
  });

  ["dark", "light"].forEach(function (t) {
    var b = document.getElementById("theme-" + t);
    if (!b) return;
    b.addEventListener("click", function () {
      applyTheme(t);
      try { localStorage.setItem("jqa_theme", t); } catch (_) {}
    });
  });

  document.querySelectorAll(".copy").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var target = document.getElementById(btn.getAttribute("data-copy"));
      if (!target || !navigator.clipboard) return;
      var label = btn.textContent;
      navigator.clipboard.writeText(target.textContent.trim()).then(function () {
        btn.textContent = btn.getAttribute("data-copied") || "Copied";
        setTimeout(function () { btn.textContent = label; }, 1600);
      }, function () {});
    });
  });

  var lb = document.getElementById("lightbox");
  var lbImg = document.getElementById("lightbox-img");
  var lbClose = document.getElementById("lightbox-close");
  var lbOpener = null;
  document.querySelectorAll("button.zoom").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var img = btn.querySelector("img");
      lbImg.src = img.currentSrc || img.src;
      lbImg.alt = img.alt;
      lbOpener = btn;
      lb.classList.add("open");
      lbClose.focus();
    });
  });
  function closeLb() {
    if (!lb.classList.contains("open")) return;
    lb.classList.remove("open");
    if (lbOpener) { lbOpener.focus(); lbOpener = null; }
  }
  lb.addEventListener("click", closeLb);
  document.addEventListener("keydown", function (e) {
    if (!lb.classList.contains("open")) return;
    if (e.key === "Escape") { e.preventDefault(); closeLb(); }
    else if (e.key === "Tab") { e.preventDefault(); lbClose.focus(); }
  });

  var saved = null;
  try { saved = localStorage.getItem("jqa_theme"); } catch (_) {}
  applyTheme(saved || (window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark"));
})();
