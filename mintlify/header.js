function updateDotspecHeader() {
  const header = document.getElementById("navbar");
  if (!header) return;

  const label = header.querySelector("#assistant-entry > span");
  if (label) label.textContent = "Ask";
}

updateDotspecHeader();
window.addEventListener("mintlify:navigate", updateDotspecHeader);
