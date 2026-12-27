/**
 * Vaidya Nidhi 2-line Embeddable Hospital Booking & Report Widget
 * Usage on https://endoworldhospital.com:
 *   <script src="https://app.vaidyanidhi.com/widgets/vaidya-widget.js" data-hospital="endoworld" data-api="https://app.vaidyanidhi.com"></script>
 *   <button data-vaidya-book>Book OPD Appointment</button>
 */
(function () {
  const script = document.currentScript;
  if (!script) return;
  const slug = script.getAttribute("data-hospital") || "endoworld";
  const apiBase = (script.getAttribute("data-api") || window.location.origin).replace(/\/$/, "");

  async function openModal() {
    const existing = document.getElementById("vn-widget-modal");
    if (existing) existing.remove();
    let info = { name: slug, theme_primary: "#0F766E", doctors: [], live_waiting_count: 0 };
    try {
      const res = await fetch(`${apiBase}/api/public/hospitals/${encodeURIComponent(slug)}`);
      if (res.ok) info = await res.json();
    } catch (_) {}

    const overlay = document.createElement("div");
    overlay.id = "vn-widget-modal";
    overlay.style.cssText = "position:fixed;inset:0;background:rgba(15,23,42,.65);display:flex;align-items:center;justify-content:center;z-index:99999;font-family:Inter,system-ui,sans-serif;padding:16px";
    const docOptions = (info.doctors || []).map((d) => `<option value="${d.username}">${d.full_name} — ${d.department}</option>`).join("");
    overlay.innerHTML = `
      <div style="background:#fff;color:#0f172a;border-radius:16px;max-width:420px;width:100%;overflow:hidden;box-shadow:0 24px 60px rgba(0,0,0,.3)">
        <div style="background:${info.theme_primary};color:#fff;padding:16px 20px;display:flex;justify-content:space-between;align-items:center">
          <div><div style="font-weight:700;font-size:16px">${info.name}</div><div style="font-size:12px;opacity:.9">Live OPD waiting: ${info.live_waiting_count || 0}</div></div>
          <button id="vn-close" style="background:none;border:none;color:#fff;font-size:20px;cursor:pointer">&times;</button>
        </div>
        <form id="vn-form" style="padding:20px;display:grid;gap:10px">
          <input required name="patient_name" placeholder="Patient full name" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px" />
          <input required name="phone" placeholder="Mobile number (WhatsApp)" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px" />
          <select name="doctor_username" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px">${docOptions || '<option value="">Any Available Doctor</option>'}</select>
          <input name="chief_complaint" placeholder="Reason for visit" style="padding:10px;border:1px solid #cbd5e1;border-radius:8px" />
          <button type="submit" style="background:${info.theme_primary};color:#fff;border:none;padding:11px;border-radius:8px;font-weight:700;cursor:pointer">Confirm OPD Token</button>
          <div id="vn-msg" style="font-size:13px"></div>
        </form>
      </div>`;
    document.body.appendChild(overlay);
    overlay.querySelector("#vn-close").onclick = () => overlay.remove();
    overlay.querySelector("#vn-form").onsubmit = async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      const body = Object.fromEntries(fd.entries());
      const msg = overlay.querySelector("#vn-msg");
      try {
        const res = await fetch(`${apiBase}/api/public/hospitals/${encodeURIComponent(slug)}/book`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || "Booking failed");
        msg.style.color = "#15803d";
        msg.textContent = `Token #${data.token_number} confirmed! UHID: ${data.uhid}`;
      } catch (err) {
        msg.style.color = "#b91c1c";
        msg.textContent = err.message;
      }
    };
  }

  document.addEventListener("click", (e) => {
    if (e.target && e.target.closest && e.target.closest("[data-vaidya-book]")) openModal();
  });
  window.VaidyaWidget = { openBooking: openModal };
})();
