(() => {
  "use strict";
  const auto = document.getElementById("logs-auto");
  if (!auto || !auto.checked) return;
  let timer = 0;
  const start = () => {
    stop();
    timer = window.setInterval(() => {
      if (!document.hidden) window.location.reload();
    }, 15000);
  };
  const stop = () => {
    if (timer) window.clearInterval(timer);
    timer = 0;
  };
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) stop();
    else start();
  });
  for (const field of document.querySelectorAll(".logs-filter input, .logs-filter select")) {
    field.addEventListener("input", stop, { once: true });
  }
  start();
})();
