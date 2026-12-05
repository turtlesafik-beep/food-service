"use strict";

// Shared public-site language state. The manual choice lives in localStorage
// under one key, separately from the cart, and is never written over by the
// browser language. The browser language is only the fallback for a visitor
// who has not chosen a language yet.
(function (global) {
    const STORAGE_KEY = "food-service-language-v1";
    const DEFAULT_LANGUAGE = "ru";
    const SUPPORTED = ["ru", "es"];

    // Keeps the manual choice alive for the current page even when storage is
    // unavailable (private mode or a full quota).
    let activeLanguage = "";

    function normalize(value) {
        const language = String(value ?? "").trim().toLowerCase();
        return SUPPORTED.includes(language) ? language : "";
    }

    function browserLanguage() {
        const languages = Array.isArray(navigator.languages) && navigator.languages.length > 0
            ? navigator.languages
            : [navigator.language || ""];
        const primary = String(languages[0] || "").trim().toLowerCase();

        // Spanish is the only translated language. Every other browser
        // language opens the Russian version, as requested.
        return primary === "es" || primary.startsWith("es-") || primary.startsWith("es_")
            ? "es"
            : DEFAULT_LANGUAGE;
    }

    function storedLanguage() {
        try {
            return normalize(localStorage.getItem(STORAGE_KEY));
        } catch (error) {
            return "";
        }
    }

    function current() {
        return activeLanguage || storedLanguage() || browserLanguage();
    }

    function applyDocument(language) {
        const value = normalize(language) || DEFAULT_LANGUAGE;
        // The Spanish storefront is Argentine, so give assistive technology
        // and spellcheckers the exact regional tag.
        document.documentElement.lang = value === "es" ? "es-AR" : value;
    }

    function save(language) {
        const value = normalize(language) || DEFAULT_LANGUAGE;
        activeLanguage = value;

        try {
            localStorage.setItem(STORAGE_KEY, value);
        } catch (error) {
            // Private mode or a full quota: the current page keeps working.
        }

        applyDocument(value);
        return value;
    }

    // Binds every [data-lang-option] button on the page, keeps the pressed
    // state in sync and reports a manual selection through onChange. Saving and
    // document language are handled here so future sections can reuse it.
    function bind(selector, onChange) {
        const buttons = Array.from(document.querySelectorAll(selector || "[data-lang-option]"));

        function sync() {
            const active = current();
            for (const button of buttons) {
                const pressed = normalize(button.dataset.langOption) === active;
                button.setAttribute("aria-pressed", pressed ? "true" : "false");
                button.classList.toggle("is-active", pressed);
            }
        }

        for (const button of buttons) {
            button.addEventListener("click", () => {
                const next = normalize(button.dataset.langOption);
                if (!next) {
                    return;
                }

                const saved = save(next);
                sync();

                if (typeof onChange === "function") {
                    onChange(saved);
                }
            });
        }

        sync();
        return { sync, current };
    }

    global.FoodServiceLang = {
        key: STORAGE_KEY,
        normalize,
        browserLanguage,
        current,
        save,
        applyDocument,
        bind
    };
})(window);
