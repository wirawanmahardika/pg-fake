// Lightweight Midtrans-compatible Snap.js simulator for pg-fake
(function (global) {
  function getBaseUrl() {
    var scripts = document.getElementsByTagName("script");
    for (var i = 0; i < scripts.length; i++) {
      var src = scripts[i].src || "";
      if (src.indexOf("/snap/snap.js") !== -1) {
        return src.split("/snap/snap.js")[0];
      }
    }
    return "";
  }

  global.snap = {
    pay: function (snapToken, options) {
      options = options || {};
      if (!snapToken) {
        if (typeof options.onError === "function") {
          options.onError({ status_message: "Missing snap token" });
        }
        return;
      }

      var baseUrl = getBaseUrl();
      var payUrl = baseUrl + "/pay/" + encodeURIComponent(snapToken) + "?embed=1";

      var overlay = document.createElement("div");
      overlay.id = "pg-fake-snap-overlay";
      overlay.style.cssText =
        "position:fixed;inset:0;z-index:99999;background:rgba(0,0,0,0.6);display:flex;align-items:center;justify-content:center;padding:16px;";

      var container = document.createElement("div");
      container.style.cssText =
        "position:relative;width:100%;max-width:460px;height:680px;max-height:92vh;background:#fff;border-radius:12px;overflow:hidden;box-shadow:0 25px 50px -12px rgba(0,0,0,0.25);";

      var closeBtn = document.createElement("button");
      closeBtn.innerHTML = "&times;";
      closeBtn.title = "Tutup";
      closeBtn.style.cssText =
        "position:absolute;top:10px;right:12px;z-index:10;width:30px;height:30px;border-radius:9999px;border:none;background:rgba(0,0,0,0.08);font-size:20px;line-height:1;cursor:pointer;";

      var iframe = document.createElement("iframe");
      iframe.src = payUrl;
      iframe.style.cssText = "width:100%;height:100%;border:0;";

      function cleanup() {
        window.removeEventListener("message", onMessage);
        if (overlay.parentNode) {
          overlay.parentNode.removeChild(overlay);
        }
      }

      function onMessage(event) {
        var data = event.data;
        if (!data || data.source !== "pg-fake-snap") return;

        if (data.type === "settlement" || data.type === "capture") {
          cleanup();
          if (typeof options.onSuccess === "function") options.onSuccess(data.payload);
        } else if (data.type === "pending") {
          if (typeof options.onPending === "function") options.onPending(data.payload);
        } else if (data.type === "deny" || data.type === "expire" || data.type === "error") {
          cleanup();
          if (typeof options.onError === "function") options.onError(data.payload);
        } else if (data.type === "close") {
          cleanup();
          if (typeof options.onClose === "function") options.onClose();
        }
      }

      closeBtn.onclick = function () {
        cleanup();
        if (typeof options.onClose === "function") options.onClose();
      };

      window.addEventListener("message", onMessage);
      container.appendChild(closeBtn);
      container.appendChild(iframe);
      overlay.appendChild(container);
      document.body.appendChild(overlay);
    },
  };
})(window);
