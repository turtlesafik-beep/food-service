"use strict";

const root = document.querySelector("#order-root");
const langCore = window.FoodServiceLang;

// Static order page copy only. Dish names, ingredients and every other value
// stored with the order are never translated or rewritten here. The language
// itself comes from the shared lang-core.js choice used by the rest of the site.
const ORDER_TEXT = {
    ru: {
        pageTitle: "Ваш заказ",
        backToMenu: "В меню",
        loading: "Загружаем заказ…",
        footer: "Домашняя кухня · Tatiana al sabor",
        backHome: "на главную",
        orderBrand: "Заказ",
        orderTitle: "Ваш заказ",
        orderNumber: "Номер заказа",
        dishes: "Блюда",
        dishColumn: "Блюдо",
        priceColumn: "Цена",
        quantityColumn: "Кол-во",
        totalColumn: "Сумма",
        total: "Итого",
        buyerTitle: "Кто покупает продукты",
        buyerSelf: "Я сам",
        buyerCompany: "Компания",
        commentTitle: "Комментарий",
        commentNote: "Можно добавить или изменить комментарий к заказу.",
        commentPlaceholder: "Пожелания к заказу",
        commentSave: "Сохранить комментарий",
        commentSaving: "Сохраняем…",
        commentSaved: "Комментарий сохранён",
        commentError: "Не удалось сохранить комментарий. Попробуйте ещё раз.",
        productsTitle: "Продукты, которые нужно купить",
        productsNote: "Отмечайте купленные продукты — галочки сохранятся и будут видны на всех устройствах.",
        noProducts: "Для этого заказа продукты не требуются.",
        customDishesTitle: "Блюда клиента",
        customDishIngredients: "Ингредиенты",
        portionOne: "порция",
        portionFew: "порции",
        portionMany: "порций",
        contactNoticeTitle: "Свяжитесь с заведением",
        contactNoticeText: "Пожалуйста, свяжитесь с нами после оформления заказа, чтобы подтвердить детали.",
        contactActionCall: "Позвонить",
        contactActionWrite: "Написать",
        contactActionOpen: "Открыть",
        contactActionTelegram: "Написать в Telegram",
        contactActionWhatsApp: "Написать в WhatsApp",
        linkTitle: "Ссылка на заказ",
        copy: "Копировать",
        linkNote: "Сохраните эту ссылку — по ней заказ можно открыть снова.",
        printPdf: "Печать / Сохранить PDF",
        copyLink: "Скопировать ссылку",
        copied: "Скопировано",
        linkCopied: "Ссылка скопирована",
        copyPrompt: "Скопируйте ссылку вручную:",
        retry: "Обновить",
        priceOnRequest: "Стоимость уточняется",
        weightGrams: "г",
        unitG: "г",
        unitMl: "мл",
        unitPcs: "шт.",
        errorIncompleteTitle: "Ссылка неполная",
        errorIncompleteText: "Откройте ссылку на заказ из сообщения или скопируйте её полностью.",
        errorNotFoundTitle: "Заказ не найден",
        errorNotFoundText: "Проверьте ссылку. Возможно, она скопирована не полностью.",
        errorLoadTitle: "Не удалось загрузить заказ",
        errorLoadStatus: "Сервер вернул ошибку {status}. Попробуйте обновить страницу.",
        errorLoadNetwork: "Проверьте подключение к интернету и обновите страницу."
    },
    es: {
        pageTitle: "Tu pedido",
        backToMenu: "Ir al menú",
        loading: "Cargando el pedido…",
        footer: "Cocina casera · Tatiana al sabor",
        backHome: "al inicio",
        orderBrand: "Pedido",
        orderTitle: "Tu pedido",
        orderNumber: "Número de pedido",
        dishes: "Platos",
        dishColumn: "Plato",
        priceColumn: "Precio",
        quantityColumn: "Cant.",
        totalColumn: "Importe",
        total: "Total",
        buyerTitle: "Quién compra los productos",
        buyerSelf: "Yo mismo",
        buyerCompany: "Empresa",
        commentTitle: "Comentario",
        commentNote: "Podés agregar o cambiar el comentario del pedido.",
        commentPlaceholder: "Indicaciones para el pedido",
        commentSave: "Guardar comentario",
        commentSaving: "Guardando…",
        commentSaved: "Comentario guardado",
        commentError: "No se pudo guardar el comentario. Intentá de nuevo.",
        productsTitle: "Productos que tenés que comprar",
        productsNote: "Marcá los productos que hayas comprado; las casillas se guardarán y se verán en todos los dispositivos.",
        noProducts: "Este pedido no requiere productos.",
        customDishesTitle: "Platos del cliente",
        customDishIngredients: "Ingredientes",
        portionOne: "porción",
        portionFew: "porciones",
        portionMany: "porciones",
        contactNoticeTitle: "Contactate con el local",
        contactNoticeText: "Después de hacer el pedido, comunicate con nosotros para confirmar los detalles.",
        contactActionCall: "Llamar",
        contactActionWrite: "Escribir",
        contactActionOpen: "Abrir",
        contactActionTelegram: "Escribir en Telegram",
        contactActionWhatsApp: "Escribir en WhatsApp",
        linkTitle: "Enlace del pedido",
        copy: "Copiar",
        linkNote: "Guardá este enlace para volver a abrir el pedido.",
        printPdf: "Imprimir / Guardar PDF",
        copyLink: "Copiar enlace",
        copied: "Copiado",
        linkCopied: "Enlace copiado",
        copyPrompt: "Copiá el enlace manualmente:",
        retry: "Actualizar",
        priceOnRequest: "Precio a consultar",
        weightGrams: "g",
        unitG: "g",
        unitMl: "ml",
        unitPcs: "u.",
        errorIncompleteTitle: "Enlace incompleto",
        errorIncompleteText: "Abrí el enlace del pedido desde el mensaje o copiá el enlace completo.",
        errorNotFoundTitle: "Pedido no encontrado",
        errorNotFoundText: "Revisá el enlace. Es posible que no se haya copiado por completo.",
        errorLoadTitle: "No se pudo cargar el pedido",
        errorLoadStatus: "El servidor devolvió el error {status}. Intentá actualizar la página.",
        errorLoadNetwork: "Revisá tu conexión a internet y actualizá la página."
    }
};

// Matches settings.MaxOrderNoticeContacts on the server. The order page keeps
// the same safety cap even if an older or hand-edited response carries more.
const MAX_ORDER_NOTICE_CONTACTS = 2;

let currentLanguage = langCore.current();
langCore.applyDocument(currentLanguage);

function orderText(key, replacements = {}) {
    const dictionary = ORDER_TEXT[currentLanguage] || ORDER_TEXT.ru;
    const value = dictionary[key] ?? ORDER_TEXT.ru[key] ?? "";

    return Object.entries(replacements).reduce(
        (text, [name, replacement]) => text.replaceAll(`{${name}}`, replacement),
        value
    );
}

function currentLocale() {
    return currentLanguage === "es" ? "es-AR" : "ru-RU";
}

function hasCyrillic(value) {
    return /[\u0400-\u04FF]/.test(value);
}

// The order response is an immutable snapshot of the values that were stored
// when the order was placed. Dish and ingredient names are always shown exactly
// as stored, without RU/ES localization. This helper stays for the remaining
// localized snapshot copy (descriptions and the selected contact). A lone "|"
// inside a normal name is not treated as a translation separator: the delimiter
// must be " | " and the two parts must look like the Russian/Spanish pair used
// by the site. The response object, the database row and the historical prices
// stay intact.
function localizeStoredText(value) {
    const text = String(value ?? "");
    const separator = text.indexOf(" | ");

    if (separator < 0) {
        return text;
    }

    const russian = text.slice(0, separator).trim();
    const spanish = text.slice(separator + 3).trim();

    if (russian === "" || spanish === "" ||
        !hasCyrillic(russian) || hasCyrillic(spanish)) {
        return text;
    }

    return currentLanguage === "es" ? spanish : russian;
}

function selectedOrderContacts() {
    return state.settings.contacts
        .filter((contact) => contact.orderNotice)
        .slice(0, MAX_ORDER_NOTICE_CONTACTS);
}

// contactTarget maps a free-form contact value to the safe action it can
// perform. Only explicit web links, e-mail addresses and phone numbers become
// links; anything else is displayed as plain text instead of an unsafe href.
// Telegram values become a single clickable card: hideAction tells the renderer
// not to show a separate label, because the whole block is the action. WhatsApp
// click-to-chat links behave the same way.
function contactTarget(value, contactName = "") {
    const raw = String(value ?? "").trim();
    if (!raw) {
        return null;
    }

    // WhatsApp is matched before the generic http rule so wa.me and
    // api.whatsapp.com links become a single clickable card instead of an
    // "Открыть" link.
    if (/^(https?:\/\/)?(www\.)?wa\.me\//i.test(raw)) {
        const href = /^https?:\/\//i.test(raw)
            ? raw
            : `https://${raw.replace(/^www\./i, "")}`;
        return {
            href,
            actionKey: "contactActionWhatsApp",
            external: true,
            hideAction: true
        };
    }
    if (/^https?:\/\/(www\.)?api\.whatsapp\.com\/send/i.test(raw)) {
        return {
            href: raw,
            actionKey: "contactActionWhatsApp",
            external: true,
            hideAction: true
        };
    }
    if (/^whatsapp:\/\//i.test(raw)) {
        // The app scheme cannot be encoded into a scannable QR, so it is
        // normalized to the equivalent https click-to-chat link.
        const query = raw.includes("?") ? raw.slice(raw.indexOf("?") + 1) : "";
        const params = new URLSearchParams(query);
        const phone = (params.get("phone") || "").replace(/\D/g, "");
        const text = params.get("text");
        const href = phone
            ? `https://wa.me/${phone}${text ? `?text=${encodeURIComponent(text)}` : ""}`
            : raw;
        return {
            href,
            actionKey: "contactActionWhatsApp",
            external: true,
            hideAction: true
        };
    }

    // Telegram is matched before the generic http rule so t.me and
    // telegram.me links get the dedicated behavior instead of "Открыть".
    if (/^(https?:\/\/)?(www\.)?(t\.me|telegram\.me)\//i.test(raw)) {
        const href = /^https?:\/\//i.test(raw)
            ? raw
            : `https://${raw.replace(/^www\./i, "")}`;
        return {
            href,
            actionKey: "contactActionTelegram",
            external: true,
            hideAction: true
        };
    }
    if (/^@[a-z0-9_]{5,32}$/i.test(raw)) {
        return {
            href: `https://t.me/${raw.slice(1)}`,
            actionKey: "contactActionTelegram",
            external: true,
            hideAction: true
        };
    }
    if (/^tg:\/\//i.test(raw)) {
        return {
            href: raw,
            actionKey: "contactActionTelegram",
            external: false,
            hideAction: true
        };
    }

    if (/^https?:\/\//i.test(raw)) {
        return { href: raw, actionKey: "contactActionOpen", external: true };
    }
    if (/^www\./i.test(raw)) {
        return { href: `https://${raw}`, actionKey: "contactActionOpen", external: true };
    }
    if (/^mailto:/i.test(raw) || /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(raw)) {
        const href = /^mailto:/i.test(raw) ? raw : `mailto:${raw}`;
        return { href, actionKey: "contactActionWrite", external: false };
    }
    // A contact named WhatsApp that stores a plain phone number is still a
    // chat link: convert the number to click-to-chat so the block and its QR
    // open WhatsApp instead of the dialer.
    const whatsappDigits = raw.replace(/\D/g, "");
    const phoneLike = /^tel:/i.test(raw) || /^[+()\d\s.\-]+$/.test(raw);
    if (phoneLike && whatsappDigits.length >= 5 &&
        /whatsapp|ватсап|вотсап|вацап/i.test(contactName)) {
        return {
            href: `https://wa.me/${whatsappDigits}`,
            actionKey: "contactActionWhatsApp",
            external: true,
            hideAction: true
        };
    }

    if (/^tel:/i.test(raw)) {
        return { href: raw, actionKey: "contactActionCall", external: false };
    }
    if (/^[+()\d\s.\-]+$/.test(raw) && (raw.match(/\d/g) || []).length >= 5) {
        return {
            href: `tel:${raw.replace(/[^\d+]/g, "")}`,
            actionKey: "contactActionCall",
            external: false
        };
    }
    return null;
}

// contactQrMarkup draws the QR locally as a scalable SVG. The payload is the
// action the contact performs (a t.me link for Telegram, a wa.me link for
// WhatsApp, tel: for phones), so scanning it on a phone opens the same thing a
// click opens on a desktop.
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
        // A value too long for a QR code simply leaves the contact without one.
        return "";
    }
}

function applyStaticCopy() {
    document.documentElement.lang = currentLanguage === "es" ? "es-AR" : currentLanguage;
    document.title = `${orderText("pageTitle")} — Tatiana al sabor`;

    document.querySelectorAll("[data-order-text]").forEach((element) => {
        element.textContent = orderText(element.dataset.orderText);
    });

    updateBrand();
}

const CURRENCY_FORMATS = {
    RUB: { prefix: "", suffix: " ₽" },
    USD: { prefix: "$", suffix: "" },
    ARS: { prefix: "ARS ", suffix: "" }
};

const DEFAULT_BRAND_NAME = "Tatiana al sabor";

function normalizeBrandName(value) {
    const name = String(value ?? "").trim();
    return name || DEFAULT_BRAND_NAME;
}

function normalizeCurrency(value) {
    if (value === "MXN") {
        return "ARS";
    }
    return CURRENCY_FORMATS[value] ? value : "RUB";
}

// Only the contact explicitly selected in the admin panel is kept for the
// confirmation notice. Invalid or incomplete rows never reach the page.
function normalizeOrderContacts(value) {
    if (!Array.isArray(value)) {
        return [];
    }

    return value
        .map((item) => ({
            name: typeof item?.name === "string" ? item.name.trim() : "",
            value: typeof item?.value === "string" ? item.value.trim() : "",
            showQr: item?.show_qr === true,
            orderNotice: item?.order_notice === true
        }))
        .filter((item) => item.name !== "" && item.value !== "");
}

const state = {
    settings: {
        brandName: DEFAULT_BRAND_NAME,
        logoUrl: "",
        showLogo: false,
        contacts: []
    }
};

const UNIT_LABELS = {
    g: "unitG",
    ml: "unitMl",
    pcs: "unitPcs"
};

function unitLabel(unit) {
    const key = UNIT_LABELS[unit];
    return key ? orderText(key) : unit;
}

// Legacy orders have no buyer value and simply omit the section. New orders
// always store one of the two known choices.
function buyerLabel(value) {
    if (value === "self") {
        return orderText("buyerSelf");
    }
    if (value === "company") {
        return orderText("buyerCompany");
    }
    return "";
}

function escapeHtml(value) {
    return String(value ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

function hasPrice(value) {
    return value !== null && value !== undefined && value !== "" && Number.isFinite(Number(value));
}

function formatMoney(value, currency) {
    const number = Number(value) || 0;
    const format = CURRENCY_FORMATS[normalizeCurrency(currency)] || CURRENCY_FORMATS.RUB;
    return `${format.prefix}${number.toLocaleString(currentLocale())}${format.suffix}`;
}

function formatPrice(value, currency) {
    return hasPrice(value) ? formatMoney(value, currency) : orderText("priceOnRequest");
}

async function loadSettings() {
    try {
        const response = await fetch(
            `/api/settings?lang=${encodeURIComponent(currentLanguage)}`,
            { cache: "no-store" }
        );

        if (!response.ok) {
            return;
        }

        const data = await response.json();
        if (!data || typeof data !== "object") {
            return;
        }

        state.settings = {
            brandName: normalizeBrandName(data.brand_name),
            logoUrl: typeof data.logo_url === "string" ? data.logo_url : "",
            showLogo: data.show_logo === true && typeof data.logo_url === "string" && data.logo_url !== "",
            contacts: normalizeOrderContacts(data.contacts)
        };
    } catch (error) {
        // Настройки недоступны: сохраняем безопасные значения по умолчанию.
    } finally {
        updateBrand();
    }
}

function updateBrand() {
    const brandName = state.settings.brandName;

    document.querySelectorAll("[data-brand-name]").forEach((element) => {
        element.textContent = brandName;
        element.title = brandName;
    });

    const brandLink = document.querySelector("[data-brand-link]");
    if (brandLink) {
        brandLink.setAttribute("aria-label", `${brandName} — ${orderText("backHome")}`);
    }

    const mark = document.querySelector("[data-brand-mark]");
    if (!mark) {
        return;
    }

    const image = mark.querySelector("[data-brand-logo]");
    if (!image) {
        return;
    }

    if (!image.dataset.fallbackBound) {
        image.dataset.fallbackBound = "true";
        image.addEventListener("error", () => {
            image.hidden = true;
            image.removeAttribute("src");
            mark.hidden = true;
        });
    }

    const logoUrl = state.settings.showLogo ? state.settings.logoUrl : "";
    if (!logoUrl) {
        image.hidden = true;
        image.removeAttribute("src");
        mark.hidden = true;
        return;
    }

    if (image.getAttribute("src") !== logoUrl) {
        image.src = logoUrl;
    }
    image.hidden = false;
    mark.hidden = false;
}

function formatQuantity(value) {
    return (Number(value) || 0).toLocaleString(currentLocale(), {
        maximumFractionDigits: 3
    });
}

function portionLabel(count) {
    let noun;
    if (currentLanguage === "es") {
        noun = orderText(count === 1 ? "portionOne" : "portionMany");
    } else {
        const mod10 = count % 10;
        const mod100 = count % 100;
        if (mod10 === 1 && mod100 !== 11) {
            noun = orderText("portionOne");
        } else if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) {
            noun = orderText("portionFew");
        } else {
            noun = orderText("portionMany");
        }
    }

    return `${count} ${noun}`;
}

function formatDate(value) {
    if (!value) {
        return "";
    }

    let iso = String(value);
    if (!iso.includes("T")) {
        iso = iso.replace(" ", "T") + "Z";
    }

    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return value;
    }

    return date.toLocaleString(currentLocale(), {
        day: "2-digit",
        month: "long",
        year: "numeric",
        hour: "2-digit",
        minute: "2-digit"
    });
}

function getToken() {
    const parts = window.location.pathname.split("/").filter(Boolean);

    if (parts[0] === "order" && parts[1]) {
        try {
            return decodeURIComponent(parts[1]);
        } catch (error) {
            return parts[1];
        }
    }

    return new URLSearchParams(window.location.search).get("token") || "";
}

async function copyText(text) {
    try {
        if (navigator.clipboard && window.isSecureContext) {
            await navigator.clipboard.writeText(text);
        } else {
            const textarea = document.createElement("textarea");
            textarea.value = text;
            textarea.style.position = "fixed";
            textarea.style.opacity = "0";
            document.body.appendChild(textarea);
            textarea.select();
            document.execCommand("copy");
            textarea.remove();
        }
        return true;
    } catch (error) {
        return false;
    }
}

function showError(title, message) {
    root.innerHTML = `
        <div class="order-error">
            <h1>${escapeHtml(title)}</h1>
            <p>${escapeHtml(message)}</p>
            <button class="order-button" type="button" id="retry-button">${escapeHtml(orderText("retry"))}</button>
        </div>
    `;

    const retryButton = root.querySelector("#retry-button");
    if (retryButton) {
        retryButton.addEventListener("click", () => window.location.reload());
    }
}

// renderOrderContactCard builds one clickable contact row for the callout.
function renderOrderContactCard(contact) {
    const name = localizeStoredText(contact.name);
    const value = localizeStoredText(contact.value);
    const target = contactTarget(contact.value, contact.name);
    const qr = contact.showQr === true
        ? contactQrMarkup(target ? target.href : contact.value)
        : "";

    const details = `
        <span class="order-contact-notice-name">${escapeHtml(name)}</span>
        <span class="order-contact-notice-value">${escapeHtml(value)}</span>
    `;

    // Telegram (and any other hideAction target) is a single clickable card:
    // the extra action label is omitted, so the block itself is the button.
    const actionMarkup = target && target.hideAction !== true
        ? `<span class="order-contact-notice-action">${escapeHtml(orderText(target.actionKey))}</span>`
        : "";

    const classes = ["order-contact-notice-contact"];
    if (actionMarkup !== "") {
        classes.push("has-action");
    }
    if (qr !== "") {
        classes.push("has-qr");
    }
    const className = classes.join(" ");
    const content = `${details}${actionMarkup}${qr}`;

    return target
        ? `<a
                class="${className}"
                href="${escapeHtml(target.href)}"${target.external ? ' target="_blank" rel="noopener noreferrer"' : ""}
            >
                ${content}
            </a>`
        : `<div class="${className}">${content}</div>`;
}

// renderOrderContactNotice builds the callout between the order header and the
// dish list. It is returned only when the administrator selected at least one
// contact, so an unselected contact list leaves no empty block on the page.
function renderOrderContactNotice(contacts) {
    const contactMarkup = contacts.map(renderOrderContactCard).join("");

    return `
        <section class="order-contact-notice" aria-labelledby="order-contact-notice-title">
            <span class="order-contact-notice-icon" aria-hidden="true">
                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" focusable="false">
                    <path d="M6.6 3h3l1.5 4-2 1.5a13 13 0 0 0 4.4 4.4L15 10.9l4 1.5v3a2 2 0 0 1-2.2 2A16 16 0 0 1 4.6 5.2 2 2 0 0 1 6.6 3Z"></path>
                </svg>
            </span>
            <div class="order-contact-notice-body">
                <h2 id="order-contact-notice-title">${escapeHtml(orderText("contactNoticeTitle"))}</h2>
                <p>${escapeHtml(orderText("contactNoticeText"))}</p>
                <div class="order-contact-notice-contacts">${contactMarkup}</div>
            </div>
        </section>
    `;
}

function renderCustomDishes(customDishes) {
    if (!Array.isArray(customDishes) || customDishes.length === 0) {
        return "";
    }

    const dishes = customDishes.map((dish) => {
        const ingredients = Array.isArray(dish.ingredients) ? dish.ingredients : [];
        const ingredientItems = ingredients.map((ingredient) => `
            <li class="order-custom-ingredient">
                <span class="order-custom-ingredient-name">${escapeHtml(ingredient.name)}</span>
                <span class="order-custom-ingredient-quantity">${escapeHtml(ingredient.quantity_text)}</span>
            </li>
        `).join("");

        return `
            <article class="order-custom-dish">
                <div class="order-custom-dish-head">
                    <h3>${escapeHtml(dish.name)}</h3>
                    <span class="order-custom-dish-quantity">${escapeHtml(portionLabel(Number(dish.quantity) || 0))}</span>
                </div>
                ${dish.description ? `<p class="order-custom-dish-description">${escapeHtml(dish.description)}</p>` : ""}
                ${ingredientItems ? `
                    <div class="order-custom-ingredients-wrap">
                        <span class="order-custom-ingredients-label">${escapeHtml(orderText("customDishIngredients"))}</span>
                        <ul class="order-custom-ingredients">${ingredientItems}</ul>
                    </div>
                ` : ""}
            </article>
        `;
    }).join("");

    return `
        <section class="order-section order-custom-dishes-section">
            <h2>${escapeHtml(orderText("customDishesTitle"))}</h2>
            <div class="order-custom-dishes">${dishes}</div>
        </section>
    `;
}

function renderOrder(order, token) {
    // Price visibility and currency come from the saved order snapshot, never
    // from the current site settings. Changing them later must not rewrite an
    // already placed order.
    const pricesVisible = order.show_prices !== false;
    const currency = normalizeCurrency(order.currency);

    const items = order.items.map((item) => `
        <tr>
            <td>
                <div class="order-item-name">${escapeHtml(item.dish_name)}</div>
                ${item.description ? `<div class="order-item-description">${escapeHtml(localizeStoredText(item.description))}</div>` : ""}
                ${item.weight_grams ? `<div class="order-item-weight">${item.weight_grams} ${escapeHtml(orderText("weightGrams"))}</div>` : ""}
            </td>
            ${pricesVisible ? `<td class="num" data-label="${escapeHtml(orderText("priceColumn"))}">${formatPrice(item.unit_price, currency)}</td>` : ""}
            <td class="num" data-label="${escapeHtml(orderText("quantityColumn"))}">${item.quantity}</td>
            ${pricesVisible ? `<td class="num" data-label="${escapeHtml(orderText("totalColumn"))}">${formatPrice(item.line_total, currency)}</td>` : ""}
        </tr>
    `).join("");

    // Older versions kept the marks only in this browser. Migrate them to the
    // shared server state once, so a device that was used before the update
    // does not lose its already placed checkmarks.
    const legacyStorageKey = `food-order-${token}-checked`;
    let legacyChecked = [];

    try {
        const parsed = JSON.parse(localStorage.getItem(legacyStorageKey) || "[]");
        if (Array.isArray(parsed)) {
            legacyChecked = parsed.filter((key) => typeof key === "string");
        }
    } catch (error) {
        legacyChecked = [];
    }

    const serverChecked = new Set(
        order.ingredients
            .filter((ingredient) => ingredient.checked)
            .map((ingredient) => `${ingredient.name}|${ingredient.unit}`)
    );
    const legacyPending = legacyChecked.filter((key) => !serverChecked.has(key));
    const legacyPendingSet = new Set(legacyPending);

    const sortedIngredients = [...order.ingredients].sort((a, b) =>
        a.name.localeCompare(b.name, currentLocale())
    );

    const ingredients = sortedIngredients.map((ingredient) => {
        const key = `${ingredient.name}|${ingredient.unit}`;
        const isChecked = ingredient.checked || legacyPendingSet.has(key);

        return `
            <li class="shopping-item">
                <label>
                    <input type="checkbox" data-name="${escapeHtml(ingredient.name)}" data-unit="${escapeHtml(ingredient.unit)}" ${isChecked ? "checked" : ""}>
                    <span class="shopping-name">${escapeHtml(ingredient.name)}</span>
                    <span class="shopping-quantity">${formatQuantity(ingredient.quantity)} ${unitLabel(ingredient.unit)}</span>
                </label>
            </li>
        `;
    }).join("");

    const currentLink = window.location.href.split("#")[0];
    const buyer = buyerLabel(order.buyer);
    const noticeContacts = selectedOrderContacts();
    const contactNotice = noticeContacts.length > 0
        ? renderOrderContactNotice(noticeContacts)
        : "";

    root.innerHTML = `
        <article class="order-card">
            <header class="order-header">
                <div>
                    <div class="order-brand">${escapeHtml(orderText("orderBrand"))}</div>
                    <h1 class="order-title">${escapeHtml(orderText("orderTitle"))}</h1>
                    <p class="order-subtitle">${formatDate(order.created_at)}</p>
                </div>
                <div class="order-number">
                    ${escapeHtml(orderText("orderNumber"))}
                    <strong>#${order.order_id}</strong>
                </div>
            </header>

            ${contactNotice}

            <section class="order-section"${order.items.length === 0 ? " hidden" : ""}>
                <h2>${escapeHtml(orderText("dishes"))}</h2>
                <div class="order-table-wrap">
                    <table class="order-table">
                        <thead>
                            <tr>
                                <th>${escapeHtml(orderText("dishColumn"))}</th>
                                ${pricesVisible ? `<th class="num">${escapeHtml(orderText("priceColumn"))}</th>` : ""}
                                <th class="num">${escapeHtml(orderText("quantityColumn"))}</th>
                                ${pricesVisible ? `<th class="num">${escapeHtml(orderText("totalColumn"))}</th>` : ""}
                            </tr>
                        </thead>
                        <tbody>
                            ${items}
                        </tbody>
                    </table>
                </div>
                ${pricesVisible ? `
                    <div class="order-total">
                        ${escapeHtml(orderText("total"))}
                        <strong>${formatPrice(order.total, currency)}</strong>
                    </div>
                ` : ""}
            </section>

            ${renderCustomDishes(order.custom_dishes)}

            ${buyer ? `
                <section class="order-section order-buyer-section">
                    <h2>${escapeHtml(orderText("buyerTitle"))}</h2>
                    <p class="order-buyer-value">${escapeHtml(buyer)}</p>
                </section>
            ` : ""}

            <section class="order-section">
                <h2>${escapeHtml(orderText("productsTitle"))}</h2>
                ${ingredients
                    ? `<ul class="shopping-list">${ingredients}</ul>
                       <p class="order-note">${escapeHtml(orderText("productsNote"))}</p>`
                    : `<p class="order-note">${escapeHtml(orderText("noProducts"))}</p>`}
            </section>

            <section class="order-section order-comment-section" aria-labelledby="order-comment-title">
                <h2 id="order-comment-title">${escapeHtml(orderText("commentTitle"))}</h2>
                <p class="order-note order-comment-note" id="order-comment-note">${escapeHtml(orderText("commentNote"))}</p>
                <textarea
                    class="order-comment-input"
                    id="order-comment-input"
                    rows="4"
                    maxlength="1000"
                    placeholder="${escapeHtml(orderText("commentPlaceholder"))}"
                    aria-labelledby="order-comment-title"
                    aria-describedby="order-comment-note"
                >${escapeHtml(order.comment || "")}</textarea>
                <p class="order-comment-print" data-order-comment-print></p>
                <div class="order-comment-actions">
                    <button class="order-button order-button-primary" type="button" id="save-order-comment">
                        ${escapeHtml(orderText("commentSave"))}
                    </button>
                    <span class="order-comment-status" id="order-comment-status" role="status" aria-live="polite"></span>
                </div>
            </section>

            <section class="order-section order-link-section">
                <h2>${escapeHtml(orderText("linkTitle"))}</h2>
                <div class="order-link-box">
                    <a href="${escapeHtml(currentLink)}">${escapeHtml(currentLink)}</a>
                    <button class="order-button" type="button" id="copy-link">${escapeHtml(orderText("copy"))}</button>
                </div>
                <p class="order-note">${escapeHtml(orderText("linkNote"))}</p>
            </section>

            <div class="order-actions">
                <button class="order-button order-button-primary" type="button" id="print-order">
                    ${escapeHtml(orderText("printPdf"))}
                </button>
                <button class="order-button" type="button" id="copy-link-bottom">
                    ${escapeHtml(orderText("copyLink"))}
                </button>
            </div>
        </article>
    `;

    const copyLink = async () => {
        const copied = await copyText(currentLink);
        const button = root.querySelector("#copy-link");
        const bottomButton = root.querySelector("#copy-link-bottom");

        if (copied) {
            if (button) button.textContent = orderText("copied");
            if (bottomButton) bottomButton.textContent = orderText("linkCopied");
            window.setTimeout(() => {
                if (button) button.textContent = orderText("copy");
                if (bottomButton) bottomButton.textContent = orderText("copyLink");
            }, 2500);
        } else {
            window.prompt(orderText("copyPrompt"), currentLink);
        }
    };

    root.querySelector("#copy-link").addEventListener("click", copyLink);
    root.querySelector("#copy-link-bottom").addEventListener("click", copyLink);

    root.querySelector("#print-order").addEventListener("click", () => {
        window.print();
    });

    const commentInput = root.querySelector("#order-comment-input");
    const commentSave = root.querySelector("#save-order-comment");
    const commentStatus = root.querySelector("#order-comment-status");
    const commentPrint = root.querySelector("[data-order-comment-print]");
    const commentSection = root.querySelector(".order-comment-section");

    function syncCommentPrint() {
        const value = commentInput.value.trim();
        commentPrint.textContent = value;
        commentSection.classList.toggle("is-empty", value === "");
    }

    syncCommentPrint();

    let commentSaving = false;

    commentInput.addEventListener("input", () => {
        syncCommentPrint();
        commentStatus.textContent = "";
        commentStatus.classList.remove("is-error");
    });

    commentSave.addEventListener("click", async () => {
        if (commentSaving) {
            return;
        }

        commentSaving = true;
        commentSave.disabled = true;
        commentSave.textContent = orderText("commentSaving");
        commentStatus.textContent = "";
        commentStatus.classList.remove("is-error");

        try {
            const comment = commentInput.value.trim();
            const response = await fetch(
                `/api/orders/${encodeURIComponent(token)}/comment`,
                {
                    method: "PUT",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ comment }),
                    cache: "no-store"
                }
            );

            if (!response.ok) {
                const error = new Error(`status ${response.status}`);
                error.status = response.status;
                throw error;
            }

            commentInput.value = comment;
            syncCommentPrint();
            commentStatus.textContent = orderText("commentSaved");
        } catch (error) {
            commentStatus.classList.add("is-error");
            commentStatus.textContent = orderText("commentError");
        } finally {
            commentSaving = false;
            commentSave.disabled = false;
            commentSave.textContent = orderText("commentSave");
        }
    });

    const checkboxes = root.querySelectorAll(".shopping-item input[type='checkbox']");

    async function saveIngredientCheck(name, unit, checked) {
        const response = await fetch(
            `/api/orders/${encodeURIComponent(token)}/ingredients/checked`,
            {
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ name, unit, checked }),
                cache: "no-store"
            }
        );

        if (!response.ok) {
            const error = new Error(`status ${response.status}`);
            error.status = response.status;
            throw error;
        }
    }

    checkboxes.forEach((checkbox) => {
        let pending = Promise.resolve();

        checkbox.addEventListener("change", () => {
            const checked = checkbox.checked;
            const name = checkbox.dataset.name;
            const unit = checkbox.dataset.unit;

            // Serialize requests for one checkbox so fast toggling cannot let
            // an older request overwrite the latest state on the server.
            pending = pending
                .catch(() => {})
                .then(() => saveIngredientCheck(name, unit, checked))
                .catch(() => {
                    // Сервер не принял отметку — возвращаем галочку в
                    // известное состояние, чтобы она не выглядела сохранённой.
                    if (checkbox.checked === checked) {
                        checkbox.checked = !checked;
                    }
                });
        });
    });

    if (legacyPending.length > 0) {
        Promise.allSettled(legacyPending.map((key) => {
            const separator = key.lastIndexOf("|");
            if (separator <= 0) {
                return Promise.resolve();
            }

            const name = key.slice(0, separator);
            const unit = key.slice(separator + 1);
            if (!name || !unit) {
                return Promise.resolve();
            }

            return saveIngredientCheck(name, unit, true).catch((error) => {
                // Ингредиент мог исчезнуть из старого локального списка —
                // такую отметку переносить некуда.
                if (error.status !== 404) {
                    throw error;
                }
            });
        })).then((results) => {
            if (results.every((result) => result.status === "fulfilled")) {
                try {
                    localStorage.removeItem(legacyStorageKey);
                } catch (error) {
                    // Приватный режим — старые локальные отметки просто
                    // останутся до следующего открытия.
                }
            }
        });
    } else {
        try {
            localStorage.removeItem(legacyStorageKey);
        } catch (error) {
            // Хранилище недоступно — удалять нечего.
        }
    }
}

async function main() {
    applyStaticCopy();
    if (window.FoodServiceLangBoot) {
        window.FoodServiceLangBoot.reveal();
    }
    await loadSettings();

    const token = getToken();

    if (!token) {
        showError(orderText("errorIncompleteTitle"), orderText("errorIncompleteText"));
        return;
    }

    try {
        const response = await fetch(`/api/orders/${encodeURIComponent(token)}`, { cache: "no-store" });

        if (response.status === 404) {
            showError(orderText("errorNotFoundTitle"), orderText("errorNotFoundText"));
            return;
        }

        if (!response.ok) {
            showError(
                orderText("errorLoadTitle"),
                orderText("errorLoadStatus", { status: response.status })
            );
            return;
        }

        const order = await response.json();
        renderOrder(order, token);
    } catch (error) {
        showError(orderText("errorLoadTitle"), orderText("errorLoadNetwork"));
    }
}

main();
