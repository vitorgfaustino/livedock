(function () {
  "use strict";
  document.addEventListener("submit", function (event) {
    var message = event.target && event.target.getAttribute("data-confirm");
    if (!message) return;
    if (!window.confirm(message)) {
      event.preventDefault();
    }
  });
})();
