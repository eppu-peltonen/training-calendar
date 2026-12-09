// Planned sessions: their dialogs, and moving them to another day by dragging. Pointer Events
// give the mouse and touch one code path; on touch a long press lifts the plan, so a swipe
// still scrolls the page.
//
// An element with data-plan-move (the URL to post its new date to) and data-plan-date can be
// dropped on an element with data-drop-date, or anywhere in a cell holding just one of those.
(function () {
  "use strict";

  const longPress = 400; // milliseconds a finger rests on a plan before it lifts
  const slop = 8; // pixels a pointer may wander before a press is no longer one

  // A dialog htmx loads opens as a modal, and a button with data-dialog-close closes it.
  document.addEventListener("htmx:afterSwap", (e) => {
    const dialog = e.detail.target.querySelector("dialog.dialog");
    if (dialog && !dialog.open) dialog.showModal();
  });
  document.addEventListener("click", (e) => {
    const close = e.target.closest("[data-dialog-close]");
    if (close) close.closest("dialog").close();
  });

  // press is the plan under a pointer that is down; it lifts into a drag once ghost is set.
  let press = null;

  document.addEventListener("pointerdown", (e) => {
    const plan = e.target.closest("[data-plan-move]");
    if (!plan || press || !e.isPrimary || e.button !== 0) return;
    press = { plan, pointer: e.pointerId, x: e.clientX, y: e.clientY, timer: 0, ghost: null, over: null };
    if (e.pointerType !== "mouse") press.timer = setTimeout(lift, longPress);
  });

  document.addEventListener("pointermove", (e) => {
    if (!press || e.pointerId !== press.pointer) return;
    if (press.ghost) {
      follow(e.clientX, e.clientY);
      return;
    }
    if (Math.hypot(e.clientX - press.x, e.clientY - press.y) <= slop) return;
    if (e.pointerType === "mouse") {
      lift();
      follow(e.clientX, e.clientY);
    } else {
      end(); // the finger moved before the long press: it is scrolling
    }
  });

  document.addEventListener("pointerup", (e) => {
    if (press && e.pointerId === press.pointer) end(true);
  });
  document.addEventListener("pointercancel", (e) => {
    if (press && e.pointerId === press.pointer) end(false);
  });

  // Once a plan is lifted, the finger drags it instead of scrolling or opening a menu.
  document.addEventListener("touchmove", (e) => {
    if (press && press.ghost) e.preventDefault();
  }, { passive: false });
  document.addEventListener("contextmenu", (e) => {
    if (press) e.preventDefault();
  });

  function lift() {
    const { plan } = press;
    const box = plan.getBoundingClientRect();
    const ghost = plan.cloneNode(true);
    ghost.removeAttribute("id");
    ghost.classList.add("plan-ghost");
    ghost.style.width = box.width + "px";
    ghost.style.left = box.left + "px";
    ghost.style.top = box.top + "px";
    document.body.append(ghost);
    plan.classList.add("plan--lifted");
    press.ghost = ghost;
    press.left = box.left - press.x;
    press.top = box.top - press.y;
    try {
      plan.setPointerCapture(press.pointer);
    } catch {
      // the pointer is already gone; pointerup or pointercancel ends the drag
    }
  }

  function follow(x, y) {
    press.ghost.style.left = x + press.left + "px";
    press.ghost.style.top = y + press.top + "px";
    const over = dropTarget(document.elementFromPoint(x, y));
    if (over === press.over) return;
    if (press.over) press.over.classList.remove("drop-target--over");
    if (over) over.classList.add("drop-target--over");
    press.over = over;
  }

  // dropTarget is the day under the pointer: the element with the date, or the only one inside
  // the nearest element around the pointer that has one.
  function dropTarget(hit) {
    for (let el = hit; el && el !== document.body; el = el.parentElement) {
      if (el.matches("[data-drop-date]")) return el;
      const days = el.querySelectorAll("[data-drop-date]");
      if (days.length === 1) return days[0];
      if (days.length > 1) return null;
    }
    return null;
  }

  function end(drop) {
    const { plan, ghost, over, timer } = press;
    clearTimeout(timer);
    press = null;
    if (!ghost) return; // a click, which opens the plan
    ghost.remove();
    plan.classList.remove("plan--lifted");
    if (over) over.classList.remove("drop-target--over");
    // The click that ends a drag must not open the plan.
    const swallow = (e) => {
      e.preventDefault();
      e.stopImmediatePropagation();
    };
    window.addEventListener("click", swallow, { capture: true, once: true });
    setTimeout(() => window.removeEventListener("click", swallow, { capture: true }), 0);
    const date = over && over.dataset.dropDate;
    if (drop && date && date !== plan.dataset.planDate) {
      htmx.ajax("POST", plan.dataset.planMove, { source: plan, values: { date }, swap: "none" });
    }
  }
})();
