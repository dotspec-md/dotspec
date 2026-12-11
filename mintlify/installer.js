// Start Windows readers on PowerShell. Keep a previous choice, including WSL.
function selectDotspecInstaller() {
  if (!/Windows/i.test(navigator.userAgent)) return;

  const tabs = Array.from(document.querySelectorAll('.ds-installer [role="tab"]'));
  const powershell = tabs.find(tab => tab.textContent.trim() === "PowerShell");
  if (!powershell || powershell.getAttribute("aria-selected") === "true") return;

  // Mintlify remembers the selected CodeGroup label across pages.
  try {
    const choice = localStorage.getItem("code");
    if (tabs.some(tab => JSON.stringify(tab.textContent.trim()) === choice)) return;
  } catch {
    // Tab selection still works when browser storage is disabled.
  }
  powershell.click();
}

selectDotspecInstaller();
window.addEventListener("mintlify:navigate", selectDotspecInstaller);
