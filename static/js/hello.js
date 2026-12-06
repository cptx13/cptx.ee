// AD-07/AD-09/AD-13: says "a person is here" once per page, so the readers
// page counts people, not scrapers. Sent on the reader's first real wheel,
// tap, click or key press on a visible page. Not on "scroll": scrapers scroll
// pages by script to load them, while a person scrolling uses the wheel, a
// touch, a key or the scrollbar, which fire the events below anyway. Events
// made by a script (isTrusted false) don't count. No timers: nothing measures
// how long anyone stays. Automated browsers (navigator.webdriver) never send
// it. The beacon carries only the page's path. No cookies, nothing stored.
(function () {
  if (!navigator.sendBeacon || navigator.webdriver) return;
  var events = ["wheel", "keydown", "pointerdown", "touchstart"];
  function hello(ev) {
    if (!ev.isTrusted || document.visibilityState === "hidden") return;
    events.forEach(function (e) { removeEventListener(e, hello, true); });
    var p = location.pathname;
    try { p = decodeURIComponent(p); } catch (e) {}
    navigator.sendBeacon("/_hello", new Blob([p], { type: "text/plain" }));
  }
  events.forEach(function (e) { addEventListener(e, hello, { capture: true, passive: true }); });
})();
