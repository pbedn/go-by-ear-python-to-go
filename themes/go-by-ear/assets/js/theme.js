{
  const storageKey = "go-by-ear-theme";
  const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");
  let preference;

  try {
    preference = localStorage.getItem(storageKey);
  } catch {
    // Theme switching still works when storage is disabled.
  }

  function applyTheme(toggle) {
    const defaultTheme = systemTheme.matches ? "dark" : "light";
    const theme = preference === "light" || preference === "dark" ? preference : defaultTheme;
    document.documentElement.dataset.theme = theme;
    if (toggle) toggle.setAttribute("aria-pressed", String(theme === "dark"));
  }

  applyTheme();
  document.addEventListener("DOMContentLoaded", () => {
    const toggle = document.querySelector("[data-theme-toggle]");
    applyTheme(toggle);
    toggle.hidden = false;

    toggle.addEventListener("click", () => {
      preference = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
      try {
        localStorage.setItem(storageKey, preference);
      } catch {
        // Keep the choice for this page.
      }
      applyTheme(toggle);
    });

    systemTheme.addEventListener("change", () => applyTheme(toggle));
  });
}
