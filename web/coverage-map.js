"use strict";

// Shared renderer for the local Buenos Aires barrio map. The same local
// GeoJSON-derived asset is used by the public coverage page and by the admin
// preview, so the list and the highlighted polygons can never drift apart.
(function (global) {
    const DATA_URL = "/coverage/barrios.json?v=20261203-coverage";

    let dataPromise = null;
    const labelControllers = new WeakMap();

    function load() {
        if (!dataPromise) {
            dataPromise = fetch(DATA_URL, { cache: "no-cache" })
                .then((response) => {
                    if (!response.ok) {
                        throw new Error("coverage data request failed");
                    }
                    return response.json();
                })
                .then((data) => {
                    if (!data || !Array.isArray(data.zones) || typeof data.viewBox !== "string") {
                        throw new Error("coverage data is invalid");
                    }
                    return data;
                })
                .catch((error) => {
                    dataPromise = null;
                    throw error;
                });
        }
        return dataPromise;
    }

    function escapeHtml(value) {
        return String(value ?? "")
            .replaceAll("&", "&amp;")
            .replaceAll("<", "&lt;")
            .replaceAll(">", "&gt;")
            .replaceAll('"', "&quot;")
            .replaceAll("'", "&#39;");
    }

    function zoneIds(data) {
        return data.zones.map((zone) => zone.id);
    }

    // A missing list (null/undefined) means the owner has not configured
    // coverage yet: every official barrio is treated as served. An explicit
    // empty array stays empty.
    function selectedFrom(configured, data) {
        if (!Array.isArray(configured)) {
            return new Set(zoneIds(data));
        }

        const known = new Set(zoneIds(data));
        return new Set(
            configured
                .map((value) => String(value ?? "").trim().toLowerCase())
                .filter((value) => known.has(value))
        );
    }

    // Touch screens have no hover, so an SVG <title> never appears there.
    // A small HTML label is shown instead: on hover for pointer devices, and
    // on tap/focus for anything else. It is positioned above the centroid of
    // the tapped barrio and kept inside the map card.
    function positionZoneLabel(target, label, zone) {
        const svg = zone.ownerSVGElement;
        const targetRect = target.getBoundingClientRect();
        if (!svg || targetRect.width === 0) {
            return;
        }

        const box = zone.getBBox();
        const matrix = zone.getScreenCTM();
        let x = targetRect.width / 2;
        let y = targetRect.height / 2;

        if (matrix) {
            const point = svg.createSVGPoint();
            point.x = box.x + box.width / 2;
            point.y = box.y + box.height / 2;
            const screen = point.matrixTransform(matrix);
            x = screen.x - targetRect.left;
            y = screen.y - targetRect.top;
        }

        const labelRect = label.getBoundingClientRect();
        const margin = 8;
        const halfWidth = labelRect.width / 2;
        const offset = 10;

        x = Math.min(
            Math.max(x, halfWidth + margin),
            targetRect.width - halfWidth - margin
        );
        y = Math.min(
            Math.max(y, labelRect.height + offset + margin),
            targetRect.height - margin
        );

        label.style.left = `${Math.round(x)}px`;
        label.style.top = `${Math.round(y)}px`;
    }

    function enableZoneLabels(target) {
        const svg = target.querySelector(".coverage-map-svg");
        if (!svg) {
            return;
        }

        labelControllers.get(target)?.abort();
        const controller = new AbortController();
        const { signal } = controller;
        labelControllers.set(target, controller);

        let label = target.querySelector(".coverage-zone-label");
        if (!label) {
            label = document.createElement("span");
            label.className = "coverage-zone-label";
            label.setAttribute("role", "status");
            label.setAttribute("aria-live", "polite");
            label.hidden = true;
            target.appendChild(label);
        }

        let active = null;
        let pinned = null;

        const zoneFrom = (node) => node instanceof Element
            ? node.closest(".coverage-zone")
            : null;

        const show = (zone) => {
            const name = zone.dataset.zoneName
                || zone.querySelector("title")?.textContent
                || "";
            if (name === "") {
                return;
            }

            active = zone;
            label.textContent = name;
            label.hidden = false;
            positionZoneLabel(target, label, zone);
        };

        const hide = () => {
            active = null;
            label.hidden = true;
        };

        target.addEventListener("pointerover", (event) => {
            if (event.pointerType === "touch") {
                return;
            }
            const zone = zoneFrom(event.target);
            if (!zone) {
                return;
            }
            // A real mouse takes over from a label pinned by an earlier tap.
            if (event.pointerType === "mouse") {
                pinned = null;
            }
            if (!pinned && zone !== active) {
                show(zone);
            }
        }, { signal });

        target.addEventListener("pointerout", (event) => {
            if (event.pointerType === "touch" || pinned || !active) {
                return;
            }
            if (zoneFrom(event.target) !== active) {
                return;
            }
            const next = zoneFrom(event.relatedTarget);
            if (next) {
                show(next);
                return;
            }
            hide();
        }, { signal });

        // Taps do not hover: pin the label to the tapped barrio, and let a
        // second tap on the same barrio (or a tap on the map background)
        // dismiss it.
        target.addEventListener("pointerup", (event) => {
            if (event.pointerType === "mouse") {
                return;
            }

            const zone = zoneFrom(event.target);
            if (!zone) {
                pinned = null;
                hide();
                return;
            }
            if (pinned === zone) {
                pinned = null;
                hide();
                return;
            }
            pinned = zone;
            show(zone);
        }, { signal });

        target.addEventListener("focusin", (event) => {
            const zone = zoneFrom(event.target);
            if (zone) {
                show(zone);
            }
        }, { signal });

        target.addEventListener("focusout", () => {
            if (!pinned) {
                hide();
            }
        }, { signal });

        target.addEventListener("keydown", (event) => {
            if (event.key !== "Escape" || !pinned) {
                return;
            }
            event.preventDefault();
            pinned = null;
            hide();
        }, { signal });

        // Tapping elsewhere on the page dismisses a pinned label.
        document.addEventListener("pointerdown", (event) => {
            if (!pinned || target.contains(event.target)) {
                return;
            }
            pinned = null;
            hide();
        }, { signal });

        // Keep the label glued to its barrio when the map is resized.
        global.addEventListener("resize", () => {
            if (!label.hidden && active) {
                positionZoneLabel(target, label, active);
            }
        }, { signal });
    }

    function render(target, configured, options = {}) {
        if (!target) {
            return Promise.resolve(null);
        }

        return load().then((data) => {
            const selected = selectedFrom(configured, data);
            const label = typeof options.label === "string" ? options.label : "";
            const interactive = options.interactive !== false;
            const paths = data.zones.map((zone) => {
                const name = escapeHtml(zone.name);
                // The custom HTML label replaces the native SVG tooltip on the
                // public map: otherwise desktop users would briefly see both.
                const attrs = interactive
                    ? `tabindex="0" role="img" aria-label="${name}"`
                    : "";
                const title = interactive ? "" : `<title>${name}</title>`;
                return `
                    <path
                        class="coverage-zone${selected.has(zone.id) ? " is-covered" : ""}"
                        data-zone-id="${escapeHtml(zone.id)}"
                        data-zone-name="${name}"
                        d="${zone.path}"
                        fill-rule="evenodd"
                        ${attrs}
                    >${title}</path>
                `;
            }).join("");

            target.innerHTML = `
                <svg
                    class="coverage-map-svg"
                    viewBox="${escapeHtml(data.viewBox)}"
                    role="img"
                    aria-label="${escapeHtml(label)}"
                    focusable="false"
                >${paths}</svg>
            `;
            target.dataset.coverageReady = "true";
            if (interactive) {
                enableZoneLabels(target);
            }
            return data;
        });
    }

    function setSelected(target, configured, data) {
        if (!target || !data || !Array.isArray(data.zones)) {
            return;
        }

        const selected = selectedFrom(configured, data);
        target.querySelectorAll(".coverage-zone").forEach((path) => {
            path.classList.toggle("is-covered", selected.has(path.dataset.zoneId));
        });
    }

    global.FoodServiceCoverageMap = {
        load,
        render,
        setSelected,
        selectedFrom
    };
})(window);
