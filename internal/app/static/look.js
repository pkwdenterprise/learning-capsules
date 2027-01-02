"use strict";
// Day or night. This runs before the page is drawn, so it never flashes the
// wrong one. The choice stays in this browser.
{
  const root = document.documentElement;
  const light = matchMedia("(prefers-color-scheme: light)");
  const now = () => root.dataset.look || (light.matches ? "day" : "night");
  const paint = () => {
    const day = now() === "day";
    if (root.dataset.look) document.querySelectorAll("meta[name=theme-color]").forEach((m) => { m.content = day ? "#faf3e7" : "#17344f"; });
    const b = document.querySelector(".look");
    if (!b) return;
    b.hidden = false;
    b.textContent = day ? "Night" : "Day";
    b.setAttribute("aria-label", day ? "Switch to dark pages" : "Switch to light pages");
  };
  try {
    const kept = localStorage.getItem("look");
    if (kept === "day" || kept === "night") root.dataset.look = kept;
  } catch { /* private browsing: follow the phone */ }
  addEventListener("DOMContentLoaded", () => {
    paint();
    document.querySelector(".look").addEventListener("click", () => {
      root.dataset.look = now() === "day" ? "night" : "day";
      try { localStorage.setItem("look", root.dataset.look); } catch { /* it still changes this page */ }
      paint();
    });
  });
  light.addEventListener("change", paint);
}
