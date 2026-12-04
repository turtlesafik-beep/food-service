"use strict";

// Keeps the mobile checkout sheet anchored to the visible part of the screen
// while the on-screen keyboard is open. iOS keeps position: fixed elements
// attached to the layout viewport, so without this the sheet and the focused
// field end up behind the keyboard.
//
// The values are exposed as CSS custom properties and are only consumed inside
// the mobile media query in menu.css. Desktop layout is not affected.
(function (global) {
    const VIEWPORT_HEIGHT = "--checkout-viewport-height";
    const KEYBOARD_INSET = "--checkout-keyboard-inset";

    function create(modal) {
        const viewport = global.visualViewport || null;
        let frame = 0;

        function clear() {
            if (!modal) {
                return;
            }

            modal.style.removeProperty(VIEWPORT_HEIGHT);
            modal.style.removeProperty(KEYBOARD_INSET);
        }

        function apply() {
            frame = 0;

            if (!modal || !modal.isConnected || modal.hidden) {
                clear();
                return;
            }

            const height = viewport ? viewport.height : global.innerHeight;
            const offsetTop = viewport ? viewport.offsetTop : 0;
            const keyboardInset = Math.max(
                0,
                global.innerHeight - height - offsetTop
            );

            modal.style.setProperty(
                VIEWPORT_HEIGHT,
                `${Math.round(height)}px`
            );
            modal.style.setProperty(
                KEYBOARD_INSET,
                `${Math.round(keyboardInset)}px`
            );
        }

        function schedule() {
            if (frame) {
                return;
            }

            frame = global.requestAnimationFrame(apply);
        }

        if (viewport) {
            viewport.addEventListener("resize", schedule);
            viewport.addEventListener("scroll", schedule);
        }
        global.addEventListener("resize", schedule);

        return {
            sync() {
                if (frame) {
                    global.cancelAnimationFrame(frame);
                    frame = 0;
                }
                apply();
            },
            reset() {
                if (frame) {
                    global.cancelAnimationFrame(frame);
                    frame = 0;
                }
                clear();
            }
        };
    }

    global.FoodServiceCheckoutViewport = { create };
})(window);
