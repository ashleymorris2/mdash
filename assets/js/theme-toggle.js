// Theme switch: cycles auto → light → dark. "auto" follows the OS setting.
// The saved choice is applied before first paint by the inline script in
// page.gohtml; this file only handles the button.
(() => {
    const key = "mdash-theme";
    const order = ["auto", "light", "dark"];
    const root = document.documentElement;
    const button = document.querySelector("[data-theme-toggle]");
    if (!button) return;

    const current = () => root.dataset.theme ?? "auto";

    function show(theme) {
        button.textContent = theme[0].toUpperCase() + theme.slice(1);
        button.setAttribute("aria-label", `Theme: ${theme}. Click to change.`);
    }

    function apply(theme) {
        if (theme === "auto") {
            delete root.dataset.theme;
        } else {
            root.dataset.theme = theme;
        }
        try {
            theme === "auto" ? localStorage.removeItem(key) : localStorage.setItem(key, theme);
        } catch {
            // storage can be unavailable (private mode, blocked); the switch still works for this page
        }
        show(theme);
    }

    button.addEventListener("click", () => {
        apply(order[(order.indexOf(current()) + 1) % order.length]);
    });

    show(current());
    button.hidden = false; // only shown once it can work
})();