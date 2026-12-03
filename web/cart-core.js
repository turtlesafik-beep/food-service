"use strict";

// Shared cart primitives used by both the main page and the gallery. The cart
// itself is still stored in localStorage under one key; this module only keeps
// the storage format, money formatting and totals identical on every page.
(function (global) {
    const CART_STORAGE_KEY = "food-service-cart-v1";

    const CURRENCY_FORMATS = {
        RUB: { prefix: "", suffix: " ₽" },
        USD: { prefix: "$", suffix: "" },
        ARS: { prefix: "ARS ", suffix: "" }
    };

    function normalizeCurrency(value) {
        if (value === "MXN") {
            return "ARS";
        }
        return CURRENCY_FORMATS[value] ? value : "RUB";
    }

    function hasPrice(value) {
        return value !== null && value !== undefined && value !== "" && Number.isFinite(Number(value));
    }

    // The Spanish storefront targets Argentina, so prices use es-AR grouping
    // (12.500,50) instead of the Russian space-separated format.
    function localeFor(language) {
        const value = String(language || "").toLowerCase();
        return value === "es" || value.startsWith("es-") ? "es-AR" : "ru-RU";
    }

    function formatMoney(value, currency, language) {
        const number = Number(value) || 0;
        const format = CURRENCY_FORMATS[normalizeCurrency(currency)] || CURRENCY_FORMATS.RUB;
        const activeLanguage = language ||
            (global.FoodServiceLang && global.FoodServiceLang.current());
        return `${format.prefix}${number.toLocaleString(localeFor(activeLanguage))}${format.suffix}`;
    }

    function formatPrice(value, currency, unknownText, language) {
        return hasPrice(value)
            ? formatMoney(value, currency, language)
            : (typeof unknownText === "string" ? unknownText : "Стоимость уточняется");
    }

    // Accepts either the raw localStorage string or an already parsed value.
    // Invalid entries are ignored and duplicate dish IDs are merged, exactly as
    // the main page has always done.
    function normalizeCart(value) {
        let parsed = value;

        if (typeof value === "string") {
            try {
                parsed = JSON.parse(value || "[]");
            } catch (error) {
                return [];
            }
        }

        if (!Array.isArray(parsed)) {
            return [];
        }

        const merged = new Map();

        for (const item of parsed) {
            const dishId = Number(item && (item.dishId ?? item.dish_id));
            const quantity = Number(item && item.quantity);

            if (!Number.isInteger(dishId) || dishId <= 0) {
                continue;
            }
            if (!Number.isInteger(quantity) || quantity <= 0) {
                continue;
            }

            merged.set(dishId, (merged.get(dishId) || 0) + quantity);
        }

        return [...merged.entries()].map(([dishId, quantity]) => ({ dishId, quantity }));
    }

    function readCart() {
        try {
            return normalizeCart(localStorage.getItem(CART_STORAGE_KEY));
        } catch (error) {
            return [];
        }
    }

    function writeCart(items) {
        try {
            localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(normalizeCart(items)));
        } catch (error) {
            // Private mode or a full storage quota: the in-memory cart still works.
        }
    }

    // Resolves cart lines against a dish lookup function. Prices are summed only
    // when every line has a known price, matching the checkout summary rules.
    function cartDetails(cart, getDish) {
        const items = [];
        let totalKnown = true;

        for (const item of cart) {
            const dish = getDish(item.dishId);
            if (!dish) {
                continue;
            }

            const lineTotal = hasPrice(dish.price)
                ? Number(dish.price) * item.quantity
                : null;

            if (lineTotal === null) {
                totalKnown = false;
            }

            items.push({
                dish,
                quantity: item.quantity,
                lineTotal
            });
        }

        return {
            items,
            totalQuantity: items.reduce((sum, item) => sum + item.quantity, 0),
            totalKnown,
            total: totalKnown
                ? items.reduce((sum, item) => sum + item.lineTotal, 0)
                : null
        };
    }

    global.FoodServiceCart = {
        key: CART_STORAGE_KEY,
        normalizeCurrency,
        hasPrice,
        formatMoney,
        formatPrice,
        normalizeCart,
        readCart,
        writeCart,
        cartDetails
    };
})(window);
