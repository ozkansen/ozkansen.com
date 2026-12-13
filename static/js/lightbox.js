(() => {
  const box = document.getElementById("lightbox");
  if (!box) return;

  const stage = box.querySelector("[data-lightbox-stage]");
  const image = box.querySelector("[data-lightbox-image]");
  const caption = box.querySelector("[data-lightbox-caption]");
  const zoomLabel = box.querySelector("[data-lightbox-zoom]");
  const original = box.querySelector("[data-lightbox-original]");
  const closeButton = box.querySelector(".lightbox-close");
  const zoomIn = box.querySelector("[data-lightbox-zoom-in]");
  const zoomOut = box.querySelector("[data-lightbox-zoom-out]");
  const resetButton = box.querySelector("[data-lightbox-reset]");

  const MIN_SCALE = 1;
  const MAX_SCALE = 6;
  const STEP = 1.35;

  let scale = 1;
  let panX = 0;
  let panY = 0;
  let previousFocus = null;
  let dragging = false;
  let dragStartX = 0;
  let dragStartY = 0;
  let dragStartPanX = 0;
  let dragStartPanY = 0;

  function clamp(value, min, max) {
    return Math.min(max, Math.max(min, value));
  }

  function clampPan() {
    if (!image.clientWidth || !image.clientHeight) return;
    const limitX = Math.max(0, (image.clientWidth * scale - stage.clientWidth) / 2 + 32);
    const limitY = Math.max(0, (image.clientHeight * scale - stage.clientHeight) / 2 + 32);
    panX = clamp(panX, -limitX, limitX);
    panY = clamp(panY, -limitY, limitY);
  }

  function apply() {
    image.style.transform = `translate3d(${panX}px, ${panY}px, 0) scale(${scale})`;
    zoomLabel.textContent = Math.round(scale * 100) + "%";
    stage.classList.toggle("is-dragging", dragging);
  }

  function reset() {
    scale = 1;
    panX = 0;
    panY = 0;
    apply();
  }

  function zoomAt(nextScale, centerX = 0, centerY = 0) {
    nextScale = clamp(nextScale, MIN_SCALE, MAX_SCALE);
    if (nextScale === scale) return;
    const ratio = nextScale / scale;
    panX = centerX - (centerX - panX) * ratio;
    panY = centerY - (centerY - panY) * ratio;
    scale = nextScale;
    clampPan();
    apply();
  }

  function zoomBy(factor) {
    zoomAt(scale * factor);
  }

  function open(link) {
    const source = link.getAttribute("data-lightbox-src") || link.getAttribute("href");
    if (!source) return;
    const url = new URL(source, window.location.href);
    if (url.origin !== window.location.origin && !["http:", "https:"].includes(url.protocol)) return;

    const alt = link.getAttribute("data-lightbox-alt") || "";
    const title = link.getAttribute("data-lightbox-caption") || "";
    previousFocus = link;
    image.src = url.href;
    image.alt = alt;
    caption.textContent = title || alt || "Görsel";
    original.href = url.href;
    box.hidden = false;
    document.documentElement.classList.add("lightbox-open");
    reset();
    closeButton.focus();
  }

  function close() {
    if (box.hidden) return;
    box.hidden = true;
    document.documentElement.classList.remove("lightbox-open");
    image.removeAttribute("src");
    image.alt = "";
    caption.textContent = "";
    original.href = "#";
    reset();
    if (previousFocus && typeof previousFocus.focus === "function") {
      previousFocus.focus();
    }
    previousFocus = null;
  }

  document.addEventListener("click", (event) => {
    const link = event.target.closest(".lightbox-open");
    if (link) {
      event.preventDefault();
      open(link);
      return;
    }
    if (event.target.closest("[data-lightbox-close]")) {
      close();
    }
  });

  image.addEventListener("load", () => {
    if (!box.hidden) reset();
  });

  zoomIn.addEventListener("click", () => zoomBy(STEP));
  zoomOut.addEventListener("click", () => zoomBy(1 / STEP));
  resetButton.addEventListener("click", reset);
  closeButton.addEventListener("click", close);

  stage.addEventListener(
    "wheel",
    (event) => {
      if (box.hidden) return;
      event.preventDefault();
      const rect = stage.getBoundingClientRect();
      const centerX = event.clientX - rect.left - rect.width / 2;
      const centerY = event.clientY - rect.top - rect.height / 2;
      zoomAt(scale * (event.deltaY < 0 ? 1.12 : 1 / 1.12), centerX, centerY);
    },
    { passive: false },
  );

  stage.addEventListener("dblclick", () => {
    if (scale > 1.05) reset();
    else zoomAt(2.5);
  });

  stage.addEventListener("pointerdown", (event) => {
    if (box.hidden || scale <= 1) return;
    if (event.target.closest("button, a")) return;
    dragging = true;
    dragStartX = event.clientX;
    dragStartY = event.clientY;
    dragStartPanX = panX;
    dragStartPanY = panY;
    stage.setPointerCapture(event.pointerId);
    apply();
  });

  stage.addEventListener("pointermove", (event) => {
    if (!dragging) return;
    panX = dragStartPanX + (event.clientX - dragStartX);
    panY = dragStartPanY + (event.clientY - dragStartY);
    clampPan();
    apply();
  });

  function endDrag(event) {
    if (!dragging) return;
    dragging = false;
    if (stage.hasPointerCapture(event.pointerId)) {
      stage.releasePointerCapture(event.pointerId);
    }
    apply();
  }

  stage.addEventListener("pointerup", endDrag);
  stage.addEventListener("pointercancel", endDrag);

  document.addEventListener("keydown", (event) => {
    if (box.hidden) return;

    if (event.key === "Escape") {
      event.preventDefault();
      close();
      return;
    }
    if (event.key === "+" || event.key === "=") {
      event.preventDefault();
      zoomBy(STEP);
      return;
    }
    if (event.key === "-") {
      event.preventDefault();
      zoomBy(1 / STEP);
      return;
    }
    if (event.key === "0") {
      event.preventDefault();
      reset();
      return;
    }
    if (event.key !== "Tab") return;

    const focusable = Array.from(box.querySelectorAll("button:not([disabled]), a[href]")).filter(
      (element) => element.offsetParent !== null,
    );
    if (focusable.length === 0) return;
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  });
})();
