"use strict";
document.documentElement.classList.add("js");

// Shows one question at a time, and the reason as soon as an answer is chosen.
// Without this script, the quiz is one page and the reasons come at the end.
const quiz = document.querySelector(".quiz");
if (quiz) {
  const sets = [...quiz.querySelectorAll("fieldset")];
  const finish = quiz.querySelector(".finish");
  const show = (n) => {
    sets.forEach((s, i) => s.classList.toggle("now", i === n));
    const first = sets[n].querySelector("legend");
    first.tabIndex = -1;
    if (n) {
      first.focus({ preventScroll: true });
      scrollTo(0, 0);
    }
  };
  sets.forEach((set, n) => {
    const check = document.createElement("button");
    check.type = "button";
    check.className = "button";
    check.textContent = "Check my answer";
    check.hidden = true;
    set.querySelector(".verdict").after(check);
    set.addEventListener("change", () => { check.hidden = false; });
    check.addEventListener("click", () => {
      const chosen = set.querySelector("input:checked").closest(".option");
      const ok = "right" in chosen.dataset;
      set.classList.add("shown");
      set.querySelectorAll(".option").forEach((o) => {
        const right = "right" in o.dataset;
        if (right) o.classList.add("right");
        else if (o === chosen) o.classList.add("wrong");
        if (right || o === chosen) o.querySelector(".because").hidden = false;
        // A disabled box isn't sent, so the choice is fixed in another way.
        o.querySelector("input").addEventListener("click", (e) => e.preventDefault());
        o.addEventListener("keydown", (e) => { if (e.key.startsWith("Arrow")) e.preventDefault(); });
      });
      set.querySelector(".verdict").textContent = ok ? "That’s right." : "Not this time.";
      check.hidden = true;
      const on = n + 1 < sets.length ? set.querySelector(".onward") : finish;
      on.hidden = false;
      on.classList.add("now");
      on.focus({ preventScroll: true });
      on.scrollIntoView({ block: "nearest" });
    });
    set.querySelector(".onward").addEventListener("click", () => show(n + 1));
  });
  show(0);

  // On a laptop: a number chooses an answer, and Enter moves on.
  addEventListener("keydown", (e) => {
    if (e.metaKey || e.ctrlKey || e.altKey || e.repeat) return;
    const set = quiz.querySelector("fieldset.now");
    const options = [...set.querySelectorAll(".option input")];
    if (!set.classList.contains("shown") && options[e.key - 1]) {
      options[e.key - 1].checked = true;
      options[e.key - 1].focus();
      set.dispatchEvent(new Event("change"));
    } else if (e.key === "Enter" && !(e.target instanceof HTMLButtonElement)) {
      e.preventDefault(); // otherwise Enter in a radio button sends the whole quiz
      [...set.querySelectorAll("button"), ...quiz.querySelectorAll(".finish.now")].find((b) => !b.hidden)?.click();
    }
  });
}

// Two quick taps on a slow connection should send a form once.
document.querySelectorAll("form").forEach((f) => f.addEventListener("submit", (e) => {
  if (f.dataset.sent) e.preventDefault();
  f.dataset.sent = "1";
}));
addEventListener("pageshow", () => document.querySelectorAll("form").forEach((f) => delete f.dataset.sent));

// Comes back to the same place in a capsule. Kept on the phone only.
const reading = document.querySelector("[data-place]");
if (reading) {
  const at = reading.dataset.place;
  try {
    const was = JSON.parse(localStorage.getItem("place") || "null");
    if (was && was.at === at && was.y > 0.05) scrollTo(0, was.y * document.documentElement.scrollHeight);
    let wait;
    addEventListener("scroll", () => {
      clearTimeout(wait);
      wait = setTimeout(() => localStorage.setItem("place", JSON.stringify({ at, y: scrollY / document.documentElement.scrollHeight })), 200);
    }, { passive: true });
  } catch { /* private browsing: start from the top */ }
}
