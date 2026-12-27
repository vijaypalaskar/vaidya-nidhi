(() => {
  const script = document.currentScript;
  const hospital = script?.dataset?.hospital || "endoworld";
  const apiBase = script?.src ? new URL(script.src).origin : window.location.origin;

  function openReportPortal() {
    if (document.getElementById("vn-report-modal")) return;
    const overlay = document.createElement("div");
    overlay.id = "vn-report-modal";
    overlay.style.cssText = "position:fixed;inset:0;background:rgba(15,23,42,.5);display:grid;place-items:center;z-index:99999;font-family:system-ui,sans-serif;";
    overlay.innerHTML = `
      <div style="background:#fff;border-radius:14px;padding:22px;width:min(420px,92vw);box-shadow:0 20px 45px rgba(0,0,0,.22)">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px;">
          <strong style="font-size:16px;color:#0f172a;">OTP-Gated Report Portal (${hospital})</strong>
          <button id="vn-rep-close" style="border:none;background:none;font-size:20px;cursor:pointer;">×</button>
        </div>
        <form id="vn-rep-form" style="display:grid;gap:10px;">
          <input name="uhid" required placeholder="UHID (e.g. EWH-26001)" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px;">
          <input name="phone" required placeholder="Registered Mobile Number" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px;">
          <div id="vn-otp-wrap" style="display:none;">
            <input name="otp_code" placeholder="Enter 6-digit OTP" style="width:100%;padding:10px;border:1px solid #cbd5e1;border-radius:8px;box-sizing:border-box;">
          </div>
          <button id="vn-rep-btn" type="submit" style="padding:10px;border:none;border-radius:8px;background:#0f766e;color:#fff;font-weight:600;cursor:pointer;">Send OTP</button>
        </form>
        <div id="vn-rep-result" style="margin-top:12px;font-size:13px;color:#334155;"></div>
      </div>`;
    document.body.appendChild(overlay);
    let otpSent = false;
    overlay.querySelector("#vn-rep-close").onclick = () => overlay.remove();
    overlay.querySelector("#vn-rep-form").onsubmit = async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      const out = overlay.querySelector("#vn-rep-result");
      const btn = overlay.querySelector("#vn-rep-btn");
      try {
        if (!otpSent) {
          out.textContent = "Sending OTP...";
          const res = await fetch(`${apiBase}/api/public/hospitals/${hospital}/report-otp`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ uhid: fd.get("uhid"), phone: fd.get("phone") }),
          });
          const data = await res.json();
          if (!res.ok) throw new Error(data.error || "Could not send OTP");
          otpSent = true;
          overlay.querySelector("#vn-otp-wrap").style.display = "block";
          btn.textContent = "Verify OTP & Fetch Reports";
          out.textContent = data.dev_code ? `OTP sent (dev code: ${data.dev_code})` : "OTP sent to registered mobile.";
          return;
        }
        out.textContent = "Verifying OTP...";
        const res = await fetch(`${apiBase}/api/public/hospitals/${hospital}/report-lookup`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ uhid: fd.get("uhid"), phone: fd.get("phone"), otp_code: fd.get("otp_code") }),
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || "Verification failed");
        const list = (data.reports || []).map((r) => `<li><strong>${r.test_name}</strong> (${r.kind}) — ${r.status}</li>`).join("");
        out.innerHTML = `<div><strong>UHID: ${data.uhid}</strong> ✓ Verified</div><ul style="padding-left:18px;margin-top:6px;">${list || "<li>No reports yet.</li>"}</ul>`;
      } catch (err) {
        out.textContent = err.message;
      }
    };
  }

  document.addEventListener("click", (e) => {
    if (e.target.closest("[data-vaidya-reports]")) openReportPortal();
  });
})();
