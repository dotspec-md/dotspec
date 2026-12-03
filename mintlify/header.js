function updateDotspecHeader() {
  const header = document.getElementById("navbar");
  if (!header) return;

  const docs = header.querySelector('.navbar-link a[href="/get-started/overview"]');
  if (docs) {
    docs.classList.add("ds-header-docs");
    const path = location.pathname.replace(/\/$/, "");
    if (path === docs.pathname) docs.setAttribute("aria-current", "page");
    else if (path && path !== "/index") docs.setAttribute("aria-current", "location");
    else docs.removeAttribute("aria-current");
  }

  const label = header.querySelector("#assistant-entry > span");
  if (label) label.textContent = "Ask";
}

updateDotspecHeader();
window.addEventListener("mintlify:navigate", updateDotspecHeader);
