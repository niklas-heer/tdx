// Three small extras for the changelog. The page is complete without them, and
// nothing here sends or stores anything.
const el = (id) => document.getElementById(id);
const links = [...document.querySelectorAll("#list a")];
const releases = [...document.querySelectorAll(".release")];

// --- Your version: everything newer is an open box ---

const plural = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;
function choose() {
  const version = el("have").value;
  const mine = version ? releases.findIndex((release) => release.id === "v" + version) : 0;
  releases.forEach((release, i) => {
    release.classList.toggle("open", i < mine);
    release.classList.toggle("done", Boolean(version) && i >= mine);
    links[i].classList.toggle("open", i < mine);
    // The boxes are drawn for the eye only. Say the same in words.
    links[i].querySelector(".state")?.remove();
    if (!version || i > mine) return;
    const state = document.createElement("span");
    state.className = "sr state";
    state.textContent = i < mine ? " (newer)" : " (your version)";
    links[i].append(state);
  });
  document.querySelector(".have")?.remove();
  if (version) {
    const note = document.createElement("span");
    note.className = "have";
    note.textContent = "You have this version";
    releases[mine].querySelector(".meta").append(note);
  }
  const steps = releases.slice(0, mine).filter((release) => release.querySelector(".before"));
  el("answer").replaceChildren();
  if (!version) return;
  if (!mine) return el("answer").append("You have the latest version.");
  el("answer").append(`${plural(mine, "newer version")}. `);
  if (!steps.length) return el("answer").append("You can upgrade right away.");
  el("answer").append("Before you upgrade, read ");
  steps.forEach((release, i) => {
    const link = document.createElement("a");
    link.href = "#" + release.id;
    link.textContent = release.id.slice(1);
    el("answer").append(i ? (i === steps.length - 1 ? " and " : ", ") : "", link);
  });
  el("answer").append(".");
}
el("have").addEventListener("change", choose);
el("yours").hidden = false;
el("hint").hidden = true;
choose();
// The browser may restore a choice after a reload, or later on the way back.
addEventListener("pageshow", choose);

// --- The arrow in the version list follows the page ---

let here = null;
function follow(event) {
  const top = (release) => release.getBoundingClientRect().top;
  let at = releases.findLastIndex((release) => top(release) < 48);
  // The last versions cannot reach the top of the window. Trust the jump there.
  if (scrollY + innerHeight >= document.documentElement.scrollHeight - 2) {
    const target = releases.findIndex((release) => "#" + release.id === location.hash);
    at = target > at && top(releases[target]) < innerHeight ? target : releases.length - 1;
  }
  const link = links[Math.max(0, at)];
  // A new window size can move the arrow out of the list without changing it.
  if (link === here && event?.type !== "resize") return;
  here?.removeAttribute("aria-current");
  here = link;
  link.setAttribute("aria-current", "true");
  // Keep the arrow visible without moving the page itself.
  const list = el("list");
  const [row, box] = [link.getBoundingClientRect(), list.getBoundingClientRect()];
  if (row.top < box.top) list.scrollTop -= box.top - row.top + row.height;
  else if (row.bottom > box.bottom) list.scrollTop += row.bottom - box.bottom + row.height;
}
addEventListener("scroll", follow, { passive: true });
addEventListener("resize", follow);
addEventListener("hashchange", follow);
follow();

// --- Copy the update commands ---

let reset;
el("copy").hidden = false;
el("copy").addEventListener("click", async () => {
  const command = el("copy").previousElementSibling;
  try {
    await navigator.clipboard.writeText(command.textContent);
    el("copy").textContent = "Copied";
    el("copied").textContent = "Commands copied.";
    clearTimeout(reset);
    reset = setTimeout(() => {
      el("copy").textContent = "Copy";
      el("copied").textContent = "";
    }, 2200);
  } catch {
    getSelection().selectAllChildren(command);
    el("copied").textContent = "Commands selected. Use your device’s Copy action.";
  }
});
