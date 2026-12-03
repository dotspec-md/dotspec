// Mint's navbar links live on the right. Put the handbook shortcut beside Home.
function updateDotspecHeader() {
  const header = document.getElementById("navbar");
  const home = header?.querySelector("a:has(.nav-logo)");
  if (!home) return;

  let docs = header.querySelector(".ds-header-docs");
  if (!docs) {
    docs = document.createElement("a");
    docs.className = "ds-header-docs";
    docs.href = "/get-started/overview";
    docs.textContent = "Docs";
    home.after(docs);
  }

  const path = location.pathname.replace(/\/$/, "");
  if (path === "/get-started/overview") docs.setAttribute("aria-current", "page");
  else if (path && path !== "/index") docs.setAttribute("aria-current", "location");
  else docs.removeAttribute("aria-current");

  const label = header.querySelector("#assistant-entry > span");
  if (label) label.textContent = "Ask";
}

updateDotspecHeader();
window.addEventListener("mintlify:navigate", updateDotspecHeader);
