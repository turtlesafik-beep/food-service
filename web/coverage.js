"use strict";

// Public coverage page. It uses the shared language state, the local barrio
// map renderer and the same contacts API as the home page, so served zones,
// their map highlight and the contact block always come from one source.
const langCore = window.FoodServiceLang;
const cartCore = window.FoodServiceCart;
const mapCore = window.FoodServiceCoverageMap;

const COVERAGE_TEXT = {
    ru: {
        navMenu: "Меню",
        navGallery: "Галерея",
        navContacts: "Контакты",
        navCoverage: "Зоны работы",
        navHowItWorks: "Как это работает",
        navCart: "Корзина",
        installApp: "Установить приложение",
        coverageEyebrow: "Зоны работы",
        coverageTitle: "Мы работаем в этих районах",
        coverageLead: "Готовим и доставляем домашнюю кухню в выбранные районы Буэнос-Айреса. Проверьте свой район в списке — карта показывает те же зоны.",
        coverageOutsideNote: "Выезд за пределы зоны обслуживания возможен по предварительному согласованию — напишите или позвоните нам.",
        coverageEmpty: "Сейчас зоны обслуживания не выбраны. Свяжитесь с нами, чтобы уточнить доставку.",
        coverageLegendServed: "Обслуживаем",
        coverageLegendNeutral: "Вне зоны обслуживания",
        coverageSource: "Границы районов: Buenos Aires Data (GCBA)",
        coverageMapLabel: "Карта районов Буэнос-Айреса с зонами обслуживания",
        coverageMapHint: "Нажмите на район, чтобы увидеть название",
        coverageCountOne: "район",
        coverageCountFew: "района",
        coverageCountMany: "районов",
        coverageMapError: "Не удалось загрузить карту районов. Обновите страницу и попробуйте ещё раз.",
        contactsEyebrow: "Связь",
        contactsTitle: "Контакты",
        contactsNote: "Нажмите на контакт, чтобы скопировать его значение.",
        contactsEmpty: "Контакты пока не указаны.",
        contactCopy: "Копировать",
        contactCopyAria: "Скопировать: {name}",
        copied: "Скопировано",
        copyFailed: "Не удалось скопировать. Выделите значение вручную.",
        footerTagline: "Домашняя кухня с понятным составом и аккуратной подачей.",
        footerOrders: "Заказы принимаются на сайте.",
        footerMenu: "К меню",
        pageTitle: "Зоны работы — Tatiana al sabor",
        pageDescription: "Районы Буэнос-Айреса, в которые мы доставляем домашнюю кухню Tatiana al sabor.",
        skipToCoverage: "Перейти к зонам работы",
        navMain: "Основная навигация",
        languageGroup: "Язык сайта",
        langRussian: "Русский язык",
        langSpanish: "Español",
        cartOpen: "Открыть меню и корзину",
        navOpen: "Открыть меню навигации",
        navClose: "Закрыть меню навигации",
        mobileNavTitle: "Навигация",
        mobileNavClose: "Закрыть меню навигации",
        mobileNav: "Мобильная навигация",
        backHome: "на главную",
        noscript: "Для работы сайта включите JavaScript."
    },
    es: {
        navMenu: "Menú",
        navGallery: "Galería",
        navContacts: "Contactos",
        navCoverage: "Zonas de cobertura",
        navHowItWorks: "Cómo funciona",
        navCart: "Carrito",
        installApp: "Instalar la aplicación",
        coverageEyebrow: "Zonas de cobertura",
        coverageTitle: "Trabajamos en estas zonas",
        coverageLead: "Cocinamos y entregamos comida casera en barrios seleccionados de Buenos Aires. Buscá tu barrio en la lista: el mapa muestra las mismas zonas.",
        coverageOutsideNote: "Las entregas fuera de la zona de cobertura se coordinan previamente: escribinos o llamanos.",
        coverageEmpty: "Por ahora no hay zonas de cobertura seleccionadas. Contactanos para consultar la entrega.",
        coverageLegendServed: "Con cobertura",
        coverageLegendNeutral: "Fuera de cobertura",
        coverageSource: "Límites de barrios: Buenos Aires Data (GCBA)",
        coverageMapLabel: "Mapa de los barrios de Buenos Aires con las zonas de cobertura",
        coverageMapHint: "Tocá un barrio para ver su nombre",
        coverageCountOne: "barrio",
        coverageCountFew: "barrios",
        coverageCountMany: "barrios",
        coverageMapError: "No se pudo cargar el mapa de barrios. Actualizá la página e intentá de nuevo.",
        contactsEyebrow: "Contacto",
        contactsTitle: "Contactos",
        contactsNote: "Tocá un contacto para copiarlo.",
        contactsEmpty: "Todavía no hay contactos.",
        contactCopy: "Copiar",
        contactCopyAria: "Copiar: {name}",
        copied: "Copiado",
        copyFailed: "No se pudo copiar. Seleccioná el valor manualmente.",
        footerTagline: "Cocina casera con una composición clara y una presentación cuidada.",
        footerOrders: "Los pedidos se realizan en el sitio web.",
        footerMenu: "Ir al menú",
        pageTitle: "Zonas de cobertura — Tatiana al sabor",
        pageDescription: "Barrios de Buenos Aires donde entregamos la cocina casera de Tatiana al sabor.",
        skipToCoverage: "Ir a las zonas de cobertura",
        navMain: "Navegación principal",
        languageGroup: "Idioma del sitio",
        langRussian: "Idioma ruso",
        langSpanish: "Español",
        cartOpen: "Abrir menú y carrito",
        navOpen: "Abrir menú de navegación",
        navClose: "Cerrar menú de navegación",
        mobileNavTitle: "Navegación",
        mobileNavClose: "Cerrar menú de navegación",
        mobileNav: "Navegación móvil",
        backHome: "al inicio",
        noscript: "Activá JavaScript para usar el sitio."
    }
};

let currentLanguage = langCore.current();
langCore.applyDocument(currentLanguage);

const coverageList = document.querySelector("#coverage-list");
const coverageEmpty = document.querySelector("#coverage-empty");
const coverageSummary = document.querySelector("#coverage-summary");
const coverageStatus = document.querySelector("#coverage-status");
const coverageMap = document.querySelector("#coverage-map");
const contactsList = document.querySelector("#coverage-contacts-list");
const contactsNote = document.querySelector("#coverage-contacts-note");
const contactsSection = document.querySelector(".coverage-contacts");
const toastStack = document.querySelector("#toast-stack");
const mobileNav = document.querySelector("#mobile-nav");
const mobileNavToggle = document.querySelector("[data-mobile-nav-toggle]");
const mobileNavClose = document.querySelector("[data-mobile-nav-close]");
const mobileNavLinks = document.querySelectorAll("[data-mobile-nav-link]");
const mobileNavMedia = window.matchMedia("(max-width: 760px)");

const state = {
    contacts: [],
    coverageConfigured: null,
    coverageData: null
};

function staticText(key) {
    const dictionary = COVERAGE_TEXT[currentLanguage] || COVERAGE_TEXT.ru;
    return dictionary[key] ?? COVERAGE_TEXT.ru[key] ?? "";
}

function textWith(key, replacements = {}) {
    return Object.entries(replacements).reduce(
        (text, [name, value]) => text.replaceAll(`{${name}}`, value),
        staticText(key)
    );
}

// The coverage heading mirrors the home page welcome block and the gallery
// title block: the public API returns effective texts where an empty string
// means the administrator intentionally hid that element. The built-in
// dictionary below is used until /api/settings responds and whenever it is
// unavailable. Text is always assigned via textContent so stored values can
// never inject markup.
function defaultCoverageCopy() {
    return {
        eyebrow: staticText("coverageEyebrow"),
        title: staticText("coverageTitle"),
        lead: staticText("coverageLead"),
        outside_note: staticText("coverageOutsideNote")
    };
}

function applyCoverageCopy(value) {
    if (!value || typeof value !== "object") {
        return;
    }

    const read = (key) => typeof value[key] === "string" ? value[key] : "";
    const copy = {
        eyebrow: read("eyebrow"),
        title: read("title"),
        lead: read("lead"),
        "outside-note": read("outside_note")
    };

    document.querySelectorAll("[data-coverage-copy]").forEach((element) => {
        const text = copy[element.dataset.coverageCopy] ?? "";
        element.textContent = text;
        element.hidden = text === "";
    });
}

function escapeHtml(value) {
    return String(value ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

function normalizeContacts(value) {
    if (!Array.isArray(value)) {
        return [];
    }

    return value
        .map((item) => ({
            name: typeof item?.name === "string" ? item.name.trim() : "",
            value: typeof item?.value === "string" ? item.value.trim() : "",
            showQr: item?.show_qr === true
        }))
        .filter((item) => item.name !== "" && item.value !== "");
}

function applyStaticCopy() {
    document.title = staticText("pageTitle");
    const pageDescription = document.querySelector('meta[name="description"]');
    if (pageDescription) {
        pageDescription.setAttribute("content", staticText("pageDescription"));
    }

    document.querySelectorAll("[data-i18n]").forEach((element) => {
        element.textContent = staticText(element.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-aria-label]").forEach((element) => {
        element.setAttribute("aria-label", staticText(element.dataset.i18nAriaLabel));
    });

    if (mobileNavToggle) {
        mobileNavToggle.setAttribute(
            "aria-label",
            staticText(mobileNav && !mobileNav.hidden ? "navClose" : "navOpen")
        );
    }

    const brandLink = document.querySelector("[data-brand-link]");
    if (brandLink) {
        const brandName = document.querySelector("[data-brand-name]")?.textContent || "Tatiana al sabor";
        brandLink.setAttribute("aria-label", `${brandName} — ${staticText("backHome")}`);
    }
}

function applyBranding(settings) {
    const brandName = typeof settings?.brand_name === "string" && settings.brand_name.trim()
        ? settings.brand_name.trim()
        : "Tatiana al sabor";
    const logoUrl = typeof settings?.logo_url === "string" ? settings.logo_url : "";
    const showLogo = settings?.show_logo === true && logoUrl !== "";

    document.querySelectorAll("[data-brand-name]").forEach((element) => {
        element.textContent = brandName;
        element.title = brandName;
    });

    const mark = document.querySelector("[data-brand-mark]");
    const image = mark ? mark.querySelector("[data-brand-logo]") : null;
    if (!mark || !image) {
        return;
    }

    image.addEventListener("error", () => {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
    }, { once: true });

    if (!showLogo) {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
        return;
    }

    image.src = logoUrl;
    image.hidden = false;
    mark.hidden = false;
}

function pluralZones(count) {
    if (currentLanguage === "es") {
        return count === 1 ? staticText("coverageCountOne") : staticText("coverageCountMany");
    }

    const mod10 = count % 10;
    const mod100 = count % 100;
    if (mod10 === 1 && mod100 !== 11) {
        return staticText("coverageCountOne");
    }
    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) {
        return staticText("coverageCountFew");
    }
    return staticText("coverageCountMany");
}

function formatZoneCount(count) {
    return `${count} ${pluralZones(count)}`;
}

function updateCoverageView() {
    if (!coverageList || !state.coverageData) {
        return;
    }

    const data = state.coverageData;
    const selected = mapCore.selectedFrom(state.coverageConfigured, data);
    const served = data.zones.filter((zone) => selected.has(zone.id));

    coverageList.setAttribute("aria-busy", "false");
    coverageList.innerHTML = served.map((zone) => `
        <li class="coverage-area">${escapeHtml(zone.name)}</li>
    `).join("");

    coverageEmpty.hidden = served.length > 0;
    coverageSummary.textContent = served.length > 0 ? formatZoneCount(served.length) : "";
    coverageStatus.textContent = "";
    coverageStatus.classList.remove("is-error");

    if (coverageMap) {
        coverageMap.setAttribute("aria-busy", "false");
        mapCore.render(coverageMap, state.coverageConfigured, {
            label: staticText("coverageMapLabel")
        }).catch(() => {
            coverageStatus.textContent = staticText("coverageMapError");
            coverageStatus.classList.add("is-error");
        });
    }
}

function renderContacts() {
    if (!contactsList) {
        return;
    }

    contactsList.setAttribute("aria-busy", "false");

    if (state.contacts.length === 0) {
        contactsList.classList.remove("has-qr");
        contactsList.innerHTML = `<p class="contacts-empty">${escapeHtml(staticText("contactsEmpty"))}</p>`;
        if (contactsNote) {
            contactsNote.hidden = true;
        }
        return;
    }

    if (contactsNote) {
        contactsNote.hidden = false;
    }

    const rendered = state.contacts.map((contact, index) => ({
        contact,
        index,
        qr: contact.showQr ? contactQrMarkup(contact.value) : ""
    }));

    contactsList.classList.toggle("has-qr", rendered.some((item) => item.qr !== ""));

    contactsList.innerHTML = rendered.map(({ contact, index, qr }) => {
        const copyMarkup = `
            <span class="contact-name">${escapeHtml(contact.name)}</span>
            <span class="contact-value">${escapeHtml(contact.value)}</span>
            <span class="contact-copy" aria-hidden="true">${escapeHtml(staticText("contactCopy"))}</span>
        `;

        if (qr === "") {
            return `
                <button
                    class="contact-card"
                    type="button"
                    data-contact-index="${index}"
                    aria-label="${escapeHtml(textWith("contactCopyAria", { name: contact.name }))}"
                >
                    ${copyMarkup}
                </button>
            `;
        }

        return `
            <button
                class="contact-card has-qr"
                type="button"
                data-contact-index="${index}"
                aria-label="${escapeHtml(textWith("contactCopyAria", { name: contact.name }))}"
            >
                <span class="contact-main">${copyMarkup}</span>
                ${qr}
            </button>
        `;
    }).join("");
}

function contactQrMarkup(value) {
    if (typeof qrcode !== "function") {
        return "";
    }

    try {
        if (qrcode.stringToBytesFuncs && qrcode.stringToBytesFuncs["UTF-8"]) {
            qrcode.stringToBytes = qrcode.stringToBytesFuncs["UTF-8"];
        }

        const qr = qrcode(0, "M");
        qr.addData(value);
        qr.make();

        const count = qr.getModuleCount();
        const margin = 4;
        const size = count + margin * 2;
        let path = "";

        for (let row = 0; row < count; row += 1) {
            let runStart = -1;
            for (let col = 0; col <= count; col += 1) {
                const dark = col < count && qr.isDark(row, col);
                if (dark && runStart < 0) {
                    runStart = col;
                } else if (!dark && runStart >= 0) {
                    const runLength = col - runStart;
                    path += `M${runStart + margin} ${row + margin}h${runLength}v1h-${runLength}z`;
                    runStart = -1;
                }
            }
        }

        return `
            <span class="contact-qr" aria-hidden="true">
                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}" shape-rendering="crispEdges" focusable="false">
                    <rect width="${size}" height="${size}" fill="#ffffff"></rect>
                    <path d="${path}" fill="#000000"></path>
                </svg>
            </span>
        `;
    } catch (error) {
        return "";
    }
}

async function copyContactValue(value) {
    const copied = await writeClipboard(value);
    toast(staticText(copied ? "copied" : "copyFailed"), copied ? "success" : "error");
}

async function writeClipboard(text) {
    if (navigator.clipboard && window.isSecureContext) {
        try {
            await navigator.clipboard.writeText(text);
            return true;
        } catch (error) {
            // Permission may be denied; the legacy path below can still work.
        }
    }

    const textarea = document.createElement("textarea");
    try {
        textarea.value = text;
        textarea.setAttribute("readonly", "");
        textarea.style.position = "fixed";
        textarea.style.top = "-1000px";
        textarea.style.opacity = "0";
        document.body.appendChild(textarea);
        textarea.select();
        textarea.setSelectionRange(0, textarea.value.length);
        return document.execCommand("copy");
    } catch (error) {
        return false;
    } finally {
        textarea.remove();
    }
}

function toast(message, type = "info") {
    if (!toastStack) {
        return;
    }

    const element = document.createElement("div");
    element.className = `toast toast-${type}`;
    element.textContent = message;
    toastStack.appendChild(element);

    window.setTimeout(() => {
        element.style.opacity = "0";
        element.style.transform = "translateY(6px)";
        window.setTimeout(() => element.remove(), 220);
    }, 3200);
}

function updateCartCount() {
    const count = cartCore ? cartCore.readCart().reduce((sum, item) => sum + item.quantity, 0) : 0;
    document.querySelectorAll("[data-cart-count]").forEach((element) => {
        element.textContent = String(count);
    });
}

function isMobileNavOpen() {
    return Boolean(mobileNav && !mobileNav.hidden);
}

function setMobileNavOpen(open, { restoreFocus = true } = {}) {
    if (!mobileNav || !mobileNavToggle) {
        return;
    }

    mobileNav.hidden = !open;
    mobileNavToggle.setAttribute("aria-expanded", open ? "true" : "false");
    mobileNavToggle.setAttribute(
        "aria-label",
        staticText(open ? "navClose" : "navOpen")
    );

    if (open) {
        mobileNavClose?.focus();
    } else if (restoreFocus && mobileNavMedia.matches) {
        mobileNavToggle.focus();
    }
}

async function loadSettings() {
    try {
        const response = await fetch(
            `/api/settings?lang=${encodeURIComponent(currentLanguage)}`,
            { cache: "no-store" }
        );
        if (!response.ok) {
            return null;
        }
        return await response.json();
    } catch (error) {
        return null;
    }
}

async function loadPage() {
    const [settings, data] = await Promise.allSettled([
        loadSettings(),
        mapCore ? mapCore.load() : Promise.reject(new Error("map module unavailable"))
    ]);

    if (settings.status === "fulfilled" && settings.value) {
        applyBranding(settings.value);
        applyCoverageCopy(settings.value.coverage_copy);
        state.contacts = normalizeContacts(settings.value.contacts);
        state.coverageConfigured = Array.isArray(settings.value.coverage_zones)
            ? settings.value.coverage_zones
            : null;
        renderContacts();
    } else {
        renderContacts();
    }

    if (data.status === "fulfilled") {
        state.coverageData = data.value;
        updateCoverageView();
    } else if (coverageStatus) {
        coverageList?.setAttribute("aria-busy", "false");
        coverageStatus.textContent = staticText("coverageMapError");
        coverageStatus.classList.add("is-error");
    }
}

let settingsRefreshInFlight = false;

// Settings are loaded with no-store, and returning to the tab refreshes them.
// A saved admin change therefore appears without a full page reload.
async function refreshSettings() {
    if (settingsRefreshInFlight) {
        return;
    }

    settingsRefreshInFlight = true;
    try {
        const settings = await loadSettings();
        if (!settings) {
            return;
        }

        applyBranding(settings);
        applyCoverageCopy(settings.coverage_copy);
        state.contacts = normalizeContacts(settings.contacts);
        state.coverageConfigured = Array.isArray(settings.coverage_zones)
            ? settings.coverage_zones
            : null;
        renderContacts();
        updateCoverageView();
    } finally {
        settingsRefreshInFlight = false;
    }
}

function bindEvents() {
    if (mobileNavToggle) {
        mobileNavToggle.addEventListener("click", () => {
            setMobileNavOpen(!isMobileNavOpen());
        });
    }

    if (mobileNavClose) {
        mobileNavClose.addEventListener("click", () => setMobileNavOpen(false));
    }

    mobileNavLinks.forEach((link) => {
        link.addEventListener("click", () => setMobileNavOpen(false, { restoreFocus: false }));
    });

    document.addEventListener("click", (event) => {
        if (!isMobileNavOpen()) {
            return;
        }

        const target = event.target;
        if (!(target instanceof Node)) {
            return;
        }
        if (mobileNav?.contains(target) || mobileNavToggle?.contains(target)) {
            return;
        }

        setMobileNavOpen(false, { restoreFocus: false });
    });

    document.addEventListener("keydown", (event) => {
        if (event.key !== "Escape" || !isMobileNavOpen()) {
            return;
        }
        event.preventDefault();
        setMobileNavOpen(false);
    });

    mobileNavMedia.addEventListener("change", (event) => {
        if (!event.matches) {
            setMobileNavOpen(false, { restoreFocus: false });
        }
    });

    window.addEventListener("storage", updateCartCount);
    window.addEventListener("focus", refreshSettings);
    document.addEventListener("visibilitychange", () => {
        if (!document.hidden) {
            refreshSettings();
        }
    });

    if (contactsList) {
        contactsList.addEventListener("click", (event) => {
            const button = event.target.closest("[data-contact-index]");
            if (!button) {
                return;
            }

            const contact = state.contacts[Number(button.dataset.contactIndex)];
            if (!contact) {
                return;
            }

            copyContactValue(contact.value);
        });
    }
}

function init() {
    applyStaticCopy();
    applyCoverageCopy(defaultCoverageCopy());
    updateCartCount();

    if (window.FoodServiceLangBoot) {
        window.FoodServiceLangBoot.reveal();
    }

    langCore.bind("[data-lang-option]", (language) => {
        currentLanguage = language;
        langCore.applyDocument(language);
        applyStaticCopy();
        applyCoverageCopy(defaultCoverageCopy());
        updateCoverageView();
        renderContacts();
        refreshSettings();
    });

    bindEvents();
    loadPage();
}

init();
