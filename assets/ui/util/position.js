// Anchored positioning for popups (menu, select, tooltip, autocomplete).
//
// The panel is `position: fixed`, measured, placed relative to the anchor's
// viewport rect, flipped to the side with more room when it would overflow,
// and sized to that side so it never has to be dragged over the anchor.
// `autoUpdate` keeps it glued through scroll and resize.
// ~90 lines instead of a positioning dependency, because the components only
// need the four sides, alignment, flip and shift.
//
// Sides are physical; alignment is logical. In a right-to-left context
// (read from the anchor's computed `direction`) `start` aligns the panel to
// the anchor's right edge, as the leading edge of RTL text is.

import { isRtl } from './dir.js';
import { visibleBounds } from './viewport.js';

const MAIN = { top: 'top', bottom: 'top', left: 'left', right: 'left' };
const OPPOSITE = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' };
// transform-origin: the panel's anchor-facing edge, at its aligned corner.
const ORIGIN_SIDE = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' };

/**
 * position(panel, anchor, { placement = 'bottom-start', offset = 4,
 *                           flip = true, matchWidth = false, minWidth = 0,
 *                           keepSide = null, padding = 8 })
 *
 * placement: side[-alignment] — side: top|bottom|left|right,
 * alignment: start|center|end (start = aligned to the anchor's leading edge:
 * its left edge in LTR, its right edge in RTL).
 * Writes physical `left`/`top` on the panel (and clears `right`/`bottom`, so
 * a logical inset in the panel's CSS cannot over-constrain it in RTL) and
 * returns { placement, side, width } (the side may have flipped). Uses layout
 * size (`offsetWidth`/`offsetHeight`) so an enter transform does not shrink
 * the first measurement.
 */
export function position(panel, anchor, opts = {}) {
  const {
    placement = 'bottom-start',
    offset = 4,
    flip = true,
    matchWidth = false,
    minWidth = 0,
    keepSide = null,
    padding = 8,
  } = opts;
  const rtl = isRtl(anchor);
  const a = anchor.getBoundingClientRect();

  // The visible area, in the layout-viewport coordinates `position: fixed`
  // and getBoundingClientRect use: shrinks above the on-screen keyboard.
  const { top: vTop, bottom: vBottom } = visibleBounds();
  const vw = window.innerWidth;
  const availW = vw > 0 ? Math.max(0, vw - padding * 2) : Infinity;

  if (matchWidth || minWidth > 0) {
    const floor = Math.max(matchWidth ? a.width : 0, minWidth);
    panel.style.minInlineSize = `${Math.min(floor, availW)}px`;
  }

  // Drop a previous constraint so a later scroll/resize can grow the panel,
  // and measure from the left edge so a previous `left` cannot squeeze a
  // `position: fixed` box into the narrow strip remaining to its right.
  panel.style.maxHeight = '';
  panel.style.maxWidth = '';
  panel.style.left = '0px';
  panel.style.right = 'auto';

  let [side, align = 'start'] = placement.split('-');
  const alongX = () => side === 'top' || side === 'bottom';
  const size = () => ({ w: panel.offsetWidth, h: panel.offsetHeight });

  let { w, h } = size();
  const space = {
    bottom: vBottom - a.bottom - offset - padding,
    top: a.top - vTop - offset - padding,
    right: vw - a.right - offset - padding,
    left: a.left - offset - padding,
  };
  const needed = () => (alongX() ? h : w);
  if (keepSide && (keepSide === side || keepSide === OPPOSITE[side]) && space[keepSide] >= needed()) {
    side = keepSide;
  } else if (flip && space[side] < needed() && space[OPPOSITE[side]] > space[side]) {
    side = OPPOSITE[side];
  }

  if (alongX()) panel.style.maxHeight = `${Math.max(0, space[side])}px`;
  else panel.style.maxWidth = `${Math.max(0, space[side])}px`;
  ({ w, h } = size());

  let x, y, cross;
  if (alongX()) {
    y = side === 'bottom' ? a.bottom + offset : a.top - offset - h;
    const lead = align === 'start' ? !rtl : align === 'end' ? rtl : null;
    x = lead === null ? a.left + a.width / 2 - w / 2 : lead ? a.left : a.right - w;
    cross = lead === null ? 'center' : lead ? 'left' : 'right';
  } else {
    x = side === 'right' ? a.right + offset : a.left - offset - w;
    y = align === 'start' ? a.top : align === 'end' ? a.bottom - h : a.top + a.height / 2 - h / 2;
    cross = align === 'start' ? 'top' : align === 'end' ? 'bottom' : 'center';
  }

  // Shift on the cross axis only — never drag the panel across the anchor.
  if (alongX()) x = Math.max(padding, Math.min(x, vw - w - padding));
  else y = Math.max(vTop + padding, Math.min(y, vBottom - h - padding));

  panel.style.left = `${x}px`;
  panel.style.top = `${y}px`;
  panel.style.right = 'auto';
  panel.style.bottom = 'auto';
  panel.style.transformOrigin = alongX()
    ? `${cross} ${ORIGIN_SIDE[side]}`
    : `${ORIGIN_SIDE[side]} ${cross}`;
  return { placement: align ? `${side}-${align}` : side, side, width: w, [MAIN[side]]: true };
}

/**
 * Keep a panel positioned while it is open. Returns a stop function.
 * Repositions on scroll anywhere (capture), resize, and anchor size change.
 * One rAF pass catches the first layout after a `ref` fires pre-insertion.
 *
 * With `steadyWidth: true`, the panel keeps at least the widest width it has
 * measured while open (still clamped to the viewport if the window narrows),
 * so filtering options inside a listbox never shrinks or slides the panel.
 * Panel-only resizes also keep the side the panel opened on while it still
 * fits there, so narrowing a flipped list does not jump it across the field.
 */
export function autoUpdate(panel, anchor, opts = {}) {
  const { steadyWidth = false, padding = 8 } = opts;
  let maxWidth = 0;
  let lastSide = null;

  const update = (panelOnly = false) => {
    if (!panel.isConnected) return;
    const res = position(panel, anchor, {
      ...opts,
      minWidth: steadyWidth ? maxWidth : (opts.minWidth || 0),
      keepSide: panelOnly ? lastSide : null,
    });
    lastSide = res.side;
    if (steadyWidth && res.width > maxWidth) {
      maxWidth = res.width;
      const vw = window.innerWidth;
      const availW = vw > 0 ? Math.max(0, vw - padding * 2) : Infinity;
      panel.style.minInlineSize = `${Math.min(maxWidth, availW)}px`;
    }
  };

  const run = () => update(false);
  run();
  const raf = typeof requestAnimationFrame === 'function' ? requestAnimationFrame(run) : 0;
  window.addEventListener('scroll', run, { capture: true, passive: true });
  window.addEventListener('resize', run, { passive: true });
  // The keyboard resizes only the visual viewport (no window resize).
  const vv = window.visualViewport;
  vv?.addEventListener('resize', run, { passive: true });
  vv?.addEventListener('scroll', run, { passive: true });
  const ro = typeof ResizeObserver === 'function'
    ? new ResizeObserver((entries) => {
      const anchorResized = entries.some((e) => e.target === anchor);
      update(!anchorResized);
    })
    : null;
  ro?.observe(anchor);
  ro?.observe(panel);
  return () => {
    if (raf) cancelAnimationFrame(raf);
    window.removeEventListener('scroll', run, { capture: true });
    window.removeEventListener('resize', run);
    vv?.removeEventListener('resize', run);
    vv?.removeEventListener('scroll', run);
    ro?.disconnect();
  };
}
