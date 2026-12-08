"use strict";

// Progressive Web App support for the public site. Android and desktop
// browsers use their own install prompt; iOS has no install prompt in any
// browser, so the install button opens a short visual guide with the system
// "Share -> Add to Home Screen" steps. No third-party libraries.
(function (global) {
    const INSTALL_BUTTON_SELECTOR = "[data-pwa-install]";
    const STANDALONE_MODES = [
        "standalone",
        "minimal-ui",
        "fullscreen",
        "window-controls-overlay"
    ];

    // iOS opens the same system share sheet in Safari, Chrome, Edge, Firefox
    // and other browsers, so one instruction works for all of them. The note
    // at the bottom covers old iOS versions and in-app browsers where the
    // "Add to Home Screen" item may be missing.
    const INSTALL_GUIDE = {
        ru: {
            eyebrow: "Приложение",
            title: "Установить приложение",
            lead: "Добавьте сайт на экран «Домой» — он откроется как обычное приложение.",
            steps: [
                {
                    title: "Нажмите «Поделиться»",
                    note: "Значок в панели браузера."
                },
                {
                    title: "Выберите «На экран „Домой“»",
                    note: "Пролистайте меню вниз — иногда пункт под «Показать ещё»."
                },
                {
                    title: "Нажмите «Добавить»",
                    note: "Готово — иконка появится на экране."
                }
            ],
            fallback: "Если пункта «На экран „Домой“» нет — откройте сайт в Safari.",
            close: "Понятно",
            copy: "Скопировать ссылку",
            copied: "Ссылка скопирована ✓",
            copyFailed: "Не удалось скопировать",
            closeLabel: "Закрыть инструкцию"
        },
        es: {
            eyebrow: "Aplicación",
            title: "Instalar la aplicación",
            lead: "Añadí el sitio a la pantalla de inicio — se abrirá como una app.",
            steps: [
                {
                    title: "Tocá «Compartir»",
                    note: "El ícono está en la barra del navegador."
                },
                {
                    title: "Elegí «Añadir a pantalla de inicio»",
                    note: "Desplazá el menú hacia abajo — a veces está en «Mostrar más»."
                },
                {
                    title: "Tocá «Añadir»",
                    note: "Listo — el ícono va a aparecer en la pantalla."
                }
            ],
            fallback: "Si no ves la opción, abrí el sitio en Safari.",
            close: "Entendido",
            copy: "Copiar enlace",
            copied: "Enlace copiado ✓",
            copyFailed: "No se pudo copiar",
            closeLabel: "Cerrar la instrucción"
        }
    };

    const STEP_ICONS = [
        '<svg viewBox="0 0 24 24"><path d="M12 3v11"></path><path d="m8 7 4-4 4 4"></path><path d="M6 11v7a1.6 1.6 0 0 0 1.6 1.6h8.8A1.6 1.6 0 0 0 18 18v-7"></path></svg>',
        '<span class="pwa-install-sheet__menu-mock"><span></span><span class="is-target"></span><span></span></span>',
        '<svg viewBox="0 0 24 24"><path d="m5 12.5 4.5 4.5L19 7.5"></path></svg>'
    ];

    let deferredPrompt = null;
    let installed = isStandalone();
    let sheet = null;
    let lastFocused = null;

    function matchesDisplayMode(mode) {
        return typeof global.matchMedia === "function" &&
            global.matchMedia(`(display-mode: ${mode})`).matches;
    }

    function isStandalone() {
        return global.navigator.standalone === true ||
            STANDALONE_MODES.some(matchesDisplayMode);
    }

    function isIOS() {
        const userAgent = global.navigator.userAgent || "";
        // iPadOS 13+ reports a desktop Mac user agent, so touch support is the
        // only reliable difference from a real Mac.
        const iPadOS = global.navigator.platform === "MacIntel" &&
            global.navigator.maxTouchPoints > 1;
        return /iPad|iPhone|iPod/.test(userAgent) || iPadOS;
    }

    function canInstall() {
        return !installed && (Boolean(deferredPrompt) || isIOS());
    }

    function currentLanguage() {
        const language = global.FoodServiceLang?.current?.();
        if (language) {
            return language;
        }
        return (document.documentElement.lang || "").startsWith("es") ? "es" : "ru";
    }

    function installGuideCopy() {
        return INSTALL_GUIDE[currentLanguage()] || INSTALL_GUIDE.ru;
    }

    function ensureInstallSheet() {
        if (sheet) {
            return sheet;
        }

        sheet = document.createElement("div");
        sheet.className = "pwa-install-sheet";
        sheet.hidden = true;
        sheet.innerHTML = `
            <div class="pwa-install-sheet__backdrop" data-pwa-sheet-close></div>
            <section class="pwa-install-sheet__panel" role="dialog" aria-modal="true"
                aria-labelledby="pwa-install-title" tabindex="-1">
                <header class="pwa-install-sheet__head">
                    <div class="pwa-install-sheet__brand">
                        <img class="pwa-install-sheet__logo" src="/media/site/icon-192.png"
                            alt="" width="46" height="46" loading="lazy">
                        <div class="pwa-install-sheet__brand-text">
                            <p class="pwa-install-sheet__eyebrow"></p>
                            <h2 class="pwa-install-sheet__title" id="pwa-install-title"></h2>
                        </div>
                    </div>
                    <button class="icon-button pwa-install-sheet__close" type="button"
                        data-pwa-sheet-close>×</button>
                </header>
                <div class="pwa-install-sheet__body">
                    <p class="pwa-install-sheet__lead"></p>
                    <ol class="pwa-install-sheet__steps"></ol>
                    <p class="pwa-install-sheet__fallback"></p>
                </div>
                <footer class="pwa-install-sheet__foot">
                    <button class="button button-primary pwa-install-sheet__done" type="button"
                        data-pwa-sheet-close></button>
                    <button class="pwa-install-sheet__copy" type="button"></button>
                </footer>
                <p class="pwa-install-sheet__live" role="status" aria-live="polite"></p>
            </section>
        `;

        const logo = sheet.querySelector(".pwa-install-sheet__logo");
        logo.addEventListener("error", () => {
            logo.hidden = true;
        });

        sheet.addEventListener("click", (event) => {
            const target = event.target instanceof Element
                ? event.target.closest("[data-pwa-sheet-close]")
                : null;
            if (target) {
                closeInstallSheet();
            }
        });

        sheet.querySelector(".pwa-install-sheet__copy").addEventListener("click", (event) => {
            void copyInstallLink(event.currentTarget);
        });

        document.addEventListener("keydown", handleSheetKeydown);
        document.body.appendChild(sheet);
        return sheet;
    }

    function renderInstallSheet() {
        const copy = installGuideCopy();
        const title = sheet.querySelector(".pwa-install-sheet__title");
        const eyebrow = sheet.querySelector(".pwa-install-sheet__eyebrow");
        const lead = sheet.querySelector(".pwa-install-sheet__lead");
        const fallback = sheet.querySelector(".pwa-install-sheet__fallback");
        const closeButton = sheet.querySelector(".pwa-install-sheet__close");
        const doneButton = sheet.querySelector(".pwa-install-sheet__done");
        const copyButton = sheet.querySelector(".pwa-install-sheet__copy");
        const live = sheet.querySelector(".pwa-install-sheet__live");
        const steps = sheet.querySelector(".pwa-install-sheet__steps");

        title.textContent = copy.title;
        eyebrow.textContent = copy.eyebrow;
        lead.textContent = copy.lead;
        fallback.textContent = copy.fallback;
        closeButton.setAttribute("aria-label", copy.closeLabel);
        doneButton.textContent = copy.close;
        copyButton.textContent = copy.copy;
        copyButton.disabled = false;
        delete copyButton.dataset.state;
        live.textContent = "";

        steps.textContent = "";
        copy.steps.forEach((step, index) => {
            const item = document.createElement("li");
            item.className = "pwa-install-sheet__step";

            const icon = document.createElement("span");
            icon.className = "pwa-install-sheet__icon pwa-install-sheet__icon--" +
                ["share", "menu", "done"][index];
            icon.dataset.step = String(index + 1);
            icon.setAttribute("aria-hidden", "true");
            icon.innerHTML = STEP_ICONS[index] || "";

            const text = document.createElement("div");
            text.className = "pwa-install-sheet__step-copy";

            const stepTitle = document.createElement("p");
            stepTitle.className = "pwa-install-sheet__step-title";
            stepTitle.textContent = step.title;

            const stepNote = document.createElement("p");
            stepNote.className = "pwa-install-sheet__step-note";
            stepNote.textContent = step.note;

            text.append(stepTitle, stepNote);
            item.append(icon, text);
            steps.appendChild(item);
        });
    }

    function openInstallSheet() {
        ensureInstallSheet();
        renderInstallSheet();
        const active = document.activeElement;
        // iOS Safari does not focus a button on tap, so a body element is not
        // a useful focus target to restore when the sheet closes.
        lastFocused = active instanceof HTMLElement && active !== document.body
            ? active
            : null;
        sheet.hidden = false;
        document.body.classList.add("pwa-sheet-open");
        sheet.querySelector(".pwa-install-sheet__panel").focus({ preventScroll: true });
    }

    function closeInstallSheet({ restoreFocus = true } = {}) {
        if (!sheet || sheet.hidden) {
            return;
        }

        sheet.hidden = true;
        document.body.classList.remove("pwa-sheet-open");

        if (!restoreFocus) {
            return;
        }

        const target = lastFocused && lastFocused.isConnected &&
            !lastFocused.closest("[hidden]")
            ? lastFocused
            : document.querySelector("[data-mobile-nav-toggle]");
        if (target instanceof HTMLElement) {
            target.focus({ preventScroll: true });
        }
        lastFocused = null;
    }

    function handleSheetKeydown(event) {
        if (!sheet || sheet.hidden) {
            return;
        }

        if (event.key === "Escape") {
            event.preventDefault();
            closeInstallSheet();
            return;
        }

        if (event.key !== "Tab") {
            return;
        }

        const panel = sheet.querySelector(".pwa-install-sheet__panel");
        const focusable = Array.from(panel.querySelectorAll(
            'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
        )).filter((element) => !element.disabled && !element.hidden);

        if (focusable.length === 0) {
            event.preventDefault();
            panel.focus({ preventScroll: true });
            return;
        }

        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (event.shiftKey &&
            (document.activeElement === first || document.activeElement === panel)) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
            event.preventDefault();
            first.focus();
        }
    }

    async function copyInstallLink(button) {
        const copy = installGuideCopy();
        const live = sheet.querySelector(".pwa-install-sheet__live");

        try {
            if (global.navigator.clipboard &&
                typeof global.navigator.clipboard.writeText === "function") {
                await global.navigator.clipboard.writeText(global.location.href);
            } else {
                fallbackCopy(global.location.href);
            }
            button.textContent = copy.copied;
            button.dataset.state = "copied";
            live.textContent = copy.copied;
            global.setTimeout(() => {
                if (!sheet || sheet.hidden) {
                    return;
                }
                button.textContent = copy.copy;
                delete button.dataset.state;
                live.textContent = "";
            }, 2600);
        } catch (error) {
            button.textContent = copy.copyFailed;
            live.textContent = copy.copyFailed;
            global.setTimeout(() => {
                if (!sheet || sheet.hidden) {
                    return;
                }
                button.textContent = copy.copy;
                live.textContent = "";
            }, 2600);
        }
    }

    function fallbackCopy(text) {
        const area = document.createElement("textarea");
        area.value = text;
        area.setAttribute("readonly", "");
        area.style.position = "fixed";
        area.style.top = "0";
        area.style.left = "0";
        area.style.opacity = "0";
        document.body.appendChild(area);
        area.select();
        area.setSelectionRange(0, area.value.length);
        const copied = document.execCommand("copy");
        area.remove();
        if (!copied) {
            throw new Error("copy command failed");
        }
    }

    function updateInstallButtons() {
        const available = canInstall();
        document.querySelectorAll(INSTALL_BUTTON_SELECTOR).forEach((button) => {
            button.hidden = !available;
        });
    }

    async function install() {
        if (installed) {
            updateInstallButtons();
            return "installed";
        }

        if (!deferredPrompt) {
            if (isIOS()) {
                openInstallSheet();
                return "ios-guide";
            }
            updateInstallButtons();
            return "unavailable";
        }

        const prompt = deferredPrompt;
        deferredPrompt = null;

        try {
            prompt.prompt();
        } catch (error) {
            updateInstallButtons();
            return "unavailable";
        }

        let outcome = "dismissed";
        try {
            const choice = await prompt.userChoice;
            outcome = choice?.outcome || outcome;
        } catch (error) {
            outcome = "dismissed";
        }

        if (outcome === "accepted") {
            installed = true;
        }
        updateInstallButtons();
        return outcome;
    }

    function bindInstallButtons() {
        document.querySelectorAll(INSTALL_BUTTON_SELECTOR).forEach((button) => {
            if (button.dataset.pwaInstallBound === "true") {
                return;
            }
            button.dataset.pwaInstallBound = "true";
            button.addEventListener("click", () => {
                void install();
            });
        });
        updateInstallButtons();
    }

    function watchDisplayMode() {
        if (typeof global.matchMedia !== "function") {
            return;
        }

        for (const mode of STANDALONE_MODES) {
            const query = global.matchMedia(`(display-mode: ${mode})`);
            if (typeof query.addEventListener !== "function") {
                continue;
            }
            query.addEventListener("change", () => {
                installed = isStandalone();
                updateInstallButtons();
            });
        }
    }

    function registerServiceWorker() {
        if (!("serviceWorker" in global.navigator)) {
            return;
        }

        global.addEventListener("load", () => {
            global.navigator.serviceWorker.register("/sw.js").catch(() => {
                // The site keeps working normally when registration fails.
            });
        });
    }

    global.addEventListener("beforeinstallprompt", (event) => {
        event.preventDefault();
        deferredPrompt = event;
        updateInstallButtons();
    });

    global.addEventListener("appinstalled", () => {
        installed = true;
        deferredPrompt = null;
        updateInstallButtons();
    });

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", bindInstallButtons, { once: true });
    } else {
        bindInstallButtons();
    }

    watchDisplayMode();
    registerServiceWorker();

    global.FoodServicePWA = {
        install,
        canInstall,
        isInstalled: () => installed,
        isIOS,
        refresh: updateInstallButtons
    };
})(window);
