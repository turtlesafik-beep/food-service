"use strict";

// International phone input for the checkout form.
//
// The country list, calling codes, as-you-type formatting and validation all
// come from the vendored libphonenumber-js bundle. No manual list of country
// masks is maintained here. The original field value is never discarded when
// the country changes: only the previous international prefix is removed.
(function (global) {
    const lib = global.libphonenumber;

    const DEFAULT_COUNTRY = "AR";

    // The ten most used countries are pinned to the top of the list. Every
    // other country supported by libphonenumber remains available below them
    // and through search.
    const POPULAR_COUNTRIES = [
        "AR", "ES", "BR", "US", "CL", "UY", "PY", "MX", "IT", "FR"
    ];

    const FALLBACK_LABELS = {
        ru: {
            search: "Поиск страны или кода",
            popular: "Популярные страны",
            all: "Все страны",
            noResults: "Страна не найдена",
            selectCountry: "Выберите страну"
        },
        es: {
            search: "Buscar país o código",
            popular: "Países populares",
            all: "Todos los países",
            noResults: "No se encontró el país",
            selectCountry: "Elegí un país"
        }
    };

    function normalizeLanguage(language) {
        return language === "es" ? "es" : "ru";
    }

    function fallbackLabels(language) {
        return FALLBACK_LABELS[normalizeLanguage(language)];
    }

    function flagFor(code) {
        return code.replace(/./g, (character) =>
            String.fromCodePoint(127397 + character.charCodeAt(0))
        );
    }

    function normalizeSearch(value) {
        const text = String(value ?? "");
        const normalized = typeof text.normalize === "function"
            ? text.normalize("NFD").replace(/[\u0300-\u036f]/g, "")
            : text;

        return normalized.toLowerCase().replace(/\s+/g, " ").trim();
    }

    function digitsOnly(value) {
        return String(value ?? "").replace(/\D+/g, "");
    }

    function createDisplayNames(language) {
        try {
            return new Intl.DisplayNames([language], { type: "region" });
        } catch (error) {
            return null;
        }
    }

    function localizedName(code, displayNames) {
        if (displayNames) {
            try {
                const name = displayNames.of(code);
                if (name && name !== code) {
                    return name;
                }
            } catch (error) {
                // Fall through to the ISO code.
            }
        }
        return code;
    }

    function buildCountries(language) {
        const displayNames = createDisplayNames(language);
        // Names in both supported languages (and English) make search work
        // even when the visitor types a country name in the other language.
        const aliasNames = [
            displayNames,
            createDisplayNames("ru"),
            createDisplayNames("es"),
            createDisplayNames("en")
        ];
        const collator = new Intl.Collator(language, { sensitivity: "base" });

        const all = lib.getCountries().map((code) => {
            const calling = lib.getCountryCallingCode(code);
            const name = localizedName(code, displayNames);
            const aliases = aliasNames
                .map((names) => localizedName(code, names))
                .join(" ");

            return {
                code,
                calling,
                name,
                flag: flagFor(code),
                search: normalizeSearch(
                    `${name} ${aliases} ${code} +${calling} ${calling}`
                )
            };
        });

        const byCode = new Map(all.map((country) => [country.code, country]));
        const popular = POPULAR_COUNTRIES
            .map((code) => byCode.get(code))
            .filter(Boolean);
        const popularSet = new Set(POPULAR_COUNTRIES);
        const others = all
            .filter((country) => !popularSet.has(country.code))
            .sort((left, right) => collator.compare(left.name, right.name));

        return {
            all,
            byCode,
            popular,
            others,
            ordered: [...popular, ...others]
        };
    }

    function createOption(country, selectedCountry) {
        const option = document.createElement("button");
        option.type = "button";
        option.className = "phone-country-option";
        option.dataset.country = country.code;
        option.setAttribute("role", "option");
        option.setAttribute(
            "aria-selected",
            country.code === selectedCountry ? "true" : "false"
        );

        const flag = document.createElement("span");
        flag.className = "phone-country-option-flag";
        flag.setAttribute("aria-hidden", "true");
        flag.textContent = country.flag;

        const name = document.createElement("span");
        name.className = "phone-country-option-name";
        name.textContent = country.name;

        const code = document.createElement("span");
        code.className = "phone-country-option-code";
        code.textContent = "+" + country.calling;

        option.append(flag, name, code);
        return option;
    }

    function create(options) {
        if (!lib || !options || !options.input || !options.button) {
            return null;
        }

        const input = options.input;
        const button = options.button;
        const flagElement = options.flag || null;
        const codeElement = options.code || null;
        const nameElement = options.name || null;

        let language = normalizeLanguage(options.language);
        let customLabels = { ...(options.labels || {}) };
        let labels = { ...fallbackLabels(language), ...customLabels };
        let selectedCountry = DEFAULT_COUNTRY;
        let countries = buildCountries(language);

        const panel = document.createElement("div");
        panel.className = "phone-country-menu";
        panel.hidden = true;
        panel.innerHTML = `
            <div class="phone-country-menu-head">
                <input class="phone-country-search" type="search" autocomplete="off" spellcheck="false">
            </div>
            <div class="phone-country-list" role="listbox"></div>
        `;
        document.body.appendChild(panel);

        const search = panel.querySelector(".phone-country-search");
        const list = panel.querySelector(".phone-country-list");

        if (!countries.byCode.has(selectedCountry)) {
            selectedCountry = DEFAULT_COUNTRY;
        }

        function emitChange() {
            if (typeof options.onChange === "function") {
                options.onChange(input.value);
            }
        }

        function renderButton() {
            const country = countries.byCode.get(selectedCountry)
                || countries.byCode.get(DEFAULT_COUNTRY);

            if (!country) {
                return;
            }

            if (flagElement) {
                flagElement.textContent = country.flag;
            }
            if (codeElement) {
                codeElement.textContent = "+" + country.calling;
            }
            if (nameElement) {
                nameElement.textContent = country.name;
            }

            if (options.setPlaceholder !== false) {
                try {
                    const example = lib.getExampleNumber(selectedCountry);
                    input.placeholder = example
                        ? example.formatInternational()
                        : "+" + country.calling;
                } catch (error) {
                    input.placeholder = "+" + country.calling;
                }
            }

            const label = `${labels.selectCountry}: ${country.name} (+${country.calling})`;
            button.setAttribute("aria-label", label);
            button.title = label;
        }

        function renderList(query) {
            const normalizedQuery = normalizeSearch(query);
            const fragment = document.createDocumentFragment();
            list.innerHTML = "";

            function appendGroup(title, items) {
                if (items.length === 0) {
                    return;
                }

                const heading = document.createElement("div");
                heading.className = "phone-country-group";
                heading.textContent = title;
                fragment.appendChild(heading);

                items.forEach((country) => {
                    fragment.appendChild(createOption(country, selectedCountry));
                });
            }

            if (normalizedQuery === "") {
                appendGroup(labels.popular, countries.popular);
                appendGroup(labels.all, countries.others);
            } else {
                const matches = countries.ordered.filter((country) =>
                    country.search.includes(normalizedQuery)
                );

                if (matches.length === 0) {
                    const empty = document.createElement("div");
                    empty.className = "phone-country-empty";
                    empty.textContent = labels.noResults;
                    fragment.appendChild(empty);
                } else {
                    matches.forEach((country) => {
                        fragment.appendChild(createOption(country, selectedCountry));
                    });
                }
            }

            list.appendChild(fragment);
        }

        function isMobileLayout() {
            return window.matchMedia("(max-width: 640px)").matches;
        }

        function mobileViewportMetrics() {
            const viewport = window.visualViewport;
            const height = viewport ? viewport.height : window.innerHeight;
            const offsetTop = viewport ? viewport.offsetTop : 0;
            const bottomInset = Math.max(
                0,
                window.innerHeight - height - offsetTop
            );

            return { height, bottomInset };
        }

        function positionPanel() {
            if (panel.hidden) {
                return;
            }

            if (isMobileLayout()) {
                const gap = 12;
                const { height, bottomInset } = mobileViewportMetrics();
                // Keep the panel above the on-screen keyboard and leave the
                // country list enough room to scroll instead of being clipped.
                const maxHeight = Math.min(
                    Math.max(0, height - gap * 2),
                    Math.max(240, height * 0.7)
                );

                panel.style.position = "fixed";
                panel.style.left = gap + "px";
                panel.style.right = gap + "px";
                panel.style.width = "auto";
                panel.style.bottom = (bottomInset + gap) + "px";
                panel.style.top = "auto";
                panel.style.maxHeight = Math.round(maxHeight) + "px";
                return;
            }

            const rect = button.getBoundingClientRect();
            const width = Math.min(380, Math.max(300, window.innerWidth - 24));
            const maxHeight = 360;
            let left = Math.min(rect.left, window.innerWidth - width - 12);
            let top = rect.bottom + 8;

            if (top + maxHeight > window.innerHeight - 12) {
                top = Math.max(12, rect.top - maxHeight - 8);
            }

            panel.style.position = "fixed";
            panel.style.left = Math.max(12, left) + "px";
            panel.style.right = "auto";
            panel.style.width = width + "px";
            panel.style.top = top + "px";
            panel.style.bottom = "auto";
            panel.style.maxHeight = "";
        }

        let positionFrame = 0;

        function handleViewportChange(event) {
            if (event && event.type === "scroll" && panel.contains(event.target)) {
                return;
            }
            if (panel.hidden || positionFrame) {
                return;
            }

            positionFrame = window.requestAnimationFrame(() => {
                positionFrame = 0;
                positionPanel();
            });
        }

        function handleDocumentPointerDown(event) {
            if (panel.contains(event.target) || button.contains(event.target)) {
                return;
            }
            close(false);
        }

        function handleDocumentKeyDown(event) {
            if (event.key === "Escape") {
                event.preventDefault();
                event.stopPropagation();
                close(true);
            }
        }

        function addOpenListeners() {
            document.addEventListener("pointerdown", handleDocumentPointerDown);
            document.addEventListener("keydown", handleDocumentKeyDown, true);
            window.addEventListener("resize", handleViewportChange);
            window.addEventListener("scroll", handleViewportChange, true);

            if (window.visualViewport) {
                window.visualViewport.addEventListener("resize", handleViewportChange);
                window.visualViewport.addEventListener("scroll", handleViewportChange);
            }
        }

        function removeOpenListeners() {
            document.removeEventListener("pointerdown", handleDocumentPointerDown);
            document.removeEventListener("keydown", handleDocumentKeyDown, true);
            window.removeEventListener("resize", handleViewportChange);
            window.removeEventListener("scroll", handleViewportChange, true);

            if (window.visualViewport) {
                window.visualViewport.removeEventListener("resize", handleViewportChange);
                window.visualViewport.removeEventListener("scroll", handleViewportChange);
            }

            if (positionFrame) {
                window.cancelAnimationFrame(positionFrame);
                positionFrame = 0;
            }
        }

        function open() {
            if (!panel.hidden) {
                return;
            }

            panel.hidden = false;
            button.setAttribute("aria-expanded", "true");
            search.value = "";
            renderList("");
            positionPanel();
            addOpenListeners();

            if (!isMobileLayout()) {
                search.focus({ preventScroll: true });
            }
        }

        function close(focusButton) {
            if (panel.hidden) {
                return;
            }

            panel.hidden = true;
            button.setAttribute("aria-expanded", "false");
            removeOpenListeners();

            if (focusButton) {
                button.focus();
            }
        }

        function caretAfterDigits(value, count) {
            if (count <= 0) {
                return 0;
            }

            let position = 0;
            let seen = 0;

            while (position < value.length && seen < count) {
                if (/\d/.test(value[position])) {
                    seen++;
                }
                position++;
            }

            return position;
        }

        function setFormattedValue(next, forceEnd) {
            const previous = input.value;

            if (next === previous) {
                return;
            }

            const caret = input.selectionStart == null ? previous.length : input.selectionStart;
            const digitsBefore = digitsOnly(previous.slice(0, caret)).length;
            input.value = next;

            if (document.activeElement === input) {
                const position = forceEnd
                    ? next.length
                    : caretAfterDigits(next, digitsBefore);
                input.setSelectionRange(position, position);
            }
        }

        function formatValue(value) {
            const text = String(value ?? "");

            if (text.trimStart().startsWith("+")) {
                return new lib.AsYouType().input(text);
            }

            return new lib.AsYouType(selectedCountry).input(text);
        }

        function reformatForCountry(previousCountry) {
            const value = input.value;

            if (value.trim() === "") {
                return;
            }

            // Keep every national digit the visitor typed. Only the previous
            // international calling code is removed, because the new country
            // supplies its own code. This is the only digit change a country
            // switch is allowed to make.
            let digits = digitsOnly(value);

            if (value.trimStart().startsWith("+")) {
                const previousCalling = lib.getCountryCallingCode(previousCountry);
                if (previousCalling && digits.startsWith(previousCalling)) {
                    digits = digits.slice(previousCalling.length);
                }
            }

            setFormattedValue(
                digits === "" ? "" : new lib.AsYouType(selectedCountry).input(digits),
                true
            );
        }

        function setCountry(code, settings) {
            const options = settings || {};

            if (!countries.byCode.has(code)) {
                return;
            }

            const previousCountry = selectedCountry;
            selectedCountry = code;

            if (options.reformat !== false) {
                reformatForCountry(previousCountry);
            }

            renderButton();

            if (options.emit !== false) {
                emitChange();
            }
        }

        function handleInput() {
            const value = input.value;
            const formatted = formatValue(value);

            if (formatted !== value) {
                setFormattedValue(formatted, false);
            }

            // A pasted or typed international number carries its own country.
            // Reflect it in the selector without rewriting the typed digits.
            const currentValue = input.value;

            if (currentValue.trimStart().startsWith("+")) {
                const parsed = lib.parsePhoneNumberFromString(currentValue.trim());

                if (parsed && parsed.country &&
                    countries.byCode.has(parsed.country) &&
                    parsed.country !== selectedCountry) {
                    selectedCountry = parsed.country;
                    renderButton();
                }
            }

            emitChange();
        }

        function selectCountry(code) {
            setCountry(code, { reformat: true, emit: true });
            close(false);
            input.focus();
        }

        input.addEventListener("input", handleInput);

        button.addEventListener("click", () => {
            if (panel.hidden) {
                open();
            } else {
                close(true);
            }
        });

        button.addEventListener("keydown", (event) => {
            if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                event.preventDefault();
                open();
                const first = list.querySelector(".phone-country-option");
                if (first) {
                    first.focus();
                }
            }
        });

        search.addEventListener("input", () => {
            renderList(search.value);
        });

        search.addEventListener("keydown", (event) => {
            if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                event.preventDefault();
                const options = list.querySelectorAll(".phone-country-option");
                const target = event.key === "ArrowDown"
                    ? options[0]
                    : options[options.length - 1];
                if (target) {
                    target.focus();
                }
            } else if (event.key === "Enter") {
                event.preventDefault();
                const options = list.querySelectorAll(".phone-country-option");
                if (options.length === 1) {
                    selectCountry(options[0].dataset.country);
                } else if (options[0]) {
                    options[0].focus();
                }
            }
        });

        list.addEventListener("click", (event) => {
            const option = event.target.closest("[data-country]");
            if (option) {
                selectCountry(option.dataset.country);
            }
        });

        list.addEventListener("keydown", (event) => {
            const options = Array.from(list.querySelectorAll(".phone-country-option"));
            const index = options.indexOf(document.activeElement);

            if (event.key === "ArrowDown") {
                event.preventDefault();
                if (options[index + 1]) {
                    options[index + 1].focus();
                }
            } else if (event.key === "ArrowUp") {
                event.preventDefault();
                if (index > 0) {
                    options[index - 1].focus();
                } else {
                    search.focus();
                }
            } else if (event.key === "Escape") {
                event.preventDefault();
                close(true);
            }
        });

        function validate() {
            const value = input.value.trim();

            if (value === "") {
                return { valid: false, reason: "empty" };
            }

            const parsed = value.startsWith("+")
                ? lib.parsePhoneNumberFromString(value)
                : lib.parsePhoneNumberFromString(value, selectedCountry);

            if (!parsed || !parsed.isValid()) {
                return { valid: false, reason: "invalid" };
            }

            return {
                valid: true,
                e164: parsed.number,
                country: parsed.country || selectedCountry
            };
        }

        function setLanguage(nextLanguage) {
            language = normalizeLanguage(nextLanguage);
            countries = buildCountries(language);

            if (!countries.byCode.has(selectedCountry)) {
                selectedCountry = DEFAULT_COUNTRY;
            }

            labels = { ...fallbackLabels(language), ...customLabels };
            renderButton();

            if (!panel.hidden) {
                renderList(search.value);
            }
        }

        function setLabels(nextLabels) {
            customLabels = { ...(nextLabels || {}) };
            labels = { ...fallbackLabels(language), ...customLabels };
            search.placeholder = labels.search;
            search.setAttribute("aria-label", labels.search);
            renderButton();

            if (!panel.hidden) {
                renderList(search.value);
            }
        }

        setLabels(labels);
        renderButton();
        renderList("");

        return {
            setLanguage,
            setLabels,
            validate,
            setCountry,
            getCountry: () => selectedCountry,
            getValue: () => input.value
        };
    }

    global.FoodServicePhone = {
        create,
        DEFAULT_COUNTRY,
        POPULAR_COUNTRIES
    };
})(window);
