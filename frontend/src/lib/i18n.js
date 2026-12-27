const STORAGE_KEY = "vn_lang";

export const languages = [
  { code: "en", label: "EN" },
  { code: "mr", label: "मराठी" },
  { code: "hi", label: "हिंदी" },
];

export const dict = {
  en: {
    brand_sub: "Hospital Operating System",
    sign_in: "Sign in",
    sign_out: "Sign out",
    overview: "Overview",
    opd: "OPD & Smart Queue",
    doctor_emr: "Doctor 3-Col EMR",
    ipd: "IPD & Bed Map",
    ot_lis: "OT, ICU & LIS/PACS",
    pharmacy: "Pharmacy & Store",
    billing: "Billing, TPA & Tally",
    canteen: "Canteen & Diet POS",
    hospitalops: "Assets, Helpdesk & Ops",
    vendors: "Outsourced Vendors",
    cmd_k: "Quick Search (Ctrl+K)",
    compliance: "NABH & ABDM",
    documents: "Documents Vault",
    users: "Roles & Users",
    integrations: "Integrations & AI",
    specialties: "10 Specialty Packs",
    superadmin: "SaaS Control Plane",
    offline: "Offline Edge Mode",
    online: "Live Sync",
    kpi_patients: "Total Patients (UHID)",
    kpi_patients_sub: "ABHA-linked directory",
    kpi_opd: "OPD Today / Waiting",
    kpi_opd_sub: "Redis live token queue",
    kpi_ipd: "IPD Occupied Beds",
    kpi_ipd_sub: "active admissions",
    kpi_revenue: "Collected Revenue",
    kpi_revenue_sub: "Razorpay Route + Ledger",
    widget_title: "2-Line Embeddable Hospital Website Widget",
    widget_desc: "Paste on any hospital domain:",
    enabled_packs: "Enabled Specialty Packs",
    open_specialties: "Open 10 Specialty Packs",
    openapi_docs: "OpenAPI 3.0 Docs",
  },
  mr: {
    brand_sub: "रुग्णालय प्रणाली",
    sign_in: "लॉग इन",
    sign_out: "बाहेर पडा",
    overview: "सारांश",
    opd: "ओपीडी व टोकन रांग",
    doctor_emr: "डॉक्टर ईएमआर",
    ipd: "आयपीडी व बेड नकाशा",
    ot_lis: "ओटी, आयसीयू व लॅब",
    pharmacy: "फार्मसी व स्टोअर",
    billing: "बिलिंग, टीपीए व टॅली",
    canteen: "कँटीन व आहार",
    hospitalops: "उपकरणे, तक्रार व सूचना",
    vendors: "आउटसोर्स कंत्राटदार",
    cmd_k: "जलद शोध (Ctrl+K)",
    compliance: "एनएबीएच व एबीडीएम",
    documents: "दस्तऐवज तिजोरी",
    users: "भूमिका व वापरकर्ते",
    integrations: "एकीकरण व एआय",
    specialties: "१० स्पेशॅलिटी पॅक्स",
    superadmin: "सुपर-अॅडमिन पॅनल",
    offline: "ऑफलाइन मोड",
    online: "लाइव्ह सिंक",
    kpi_patients: "एकूण रुग्ण (UHID)",
    kpi_patients_sub: "ABHA जोडलेली यादी",
    kpi_opd: "आजची ओपीडी / प्रतीक्षेत",
    kpi_opd_sub: "Redis लाइव्ह टोकन रांग",
    kpi_ipd: "आयपीडी भरलेले बेड",
    kpi_ipd_sub: "सक्रिय दाखल रुग्ण",
    kpi_revenue: "जमा महसूल",
    kpi_revenue_sub: "Razorpay Route + खातेवही",
    widget_title: "२-ओळींचे वेबसाइट बुकिंग विजेट",
    widget_desc: "कोणत्याही रुग्णालय वेबसाइटवर पेस्ट करा:",
    enabled_packs: "सक्रिय स्पेशॅलिटी पॅक्स",
    open_specialties: "१० स्पेशॅलिटी पॅक्स उघडा",
    openapi_docs: "OpenAPI 3.0 दस्तऐवज",
  },
  hi: {
    brand_sub: "अस्पताल ऑपरेटिंग सिस्टम",
    sign_in: "लॉग इन",
    sign_out: "साइन आउट",
    overview: "सारांश",
    opd: "ओपीडी व टोकन कतार",
    doctor_emr: "डॉक्टर ईएमआर",
    ipd: "आईपीडी व बेड मैप",
    ot_lis: "ओटी, आईसीयू व लैब",
    pharmacy: "फार्मेसी व स्टोर",
    billing: "बिलिंग, टीपीए व टैली",
    canteen: "कैंटीन व आहार",
    hospitalops: "उपकरण, हेल्पडेस्क व सूचना",
    vendors: "आउटसोर्स ठेकेदार",
    cmd_k: "त्वरित खोज (Ctrl+K)",
    compliance: "एनएबीएच व एबीडीएम",
    documents: "दस्तावेज़ वॉल्ट",
    users: "भूमिकाएँ व उपयोगकर्ता",
    integrations: "एकीकरण व एआई",
    specialties: "10 स्पेशलिटी पैक",
    superadmin: "सुपर-एडमिन पैनल",
    offline: "ऑफलाइन मोड",
    online: "लाइव सिंक",
    kpi_patients: "कुल मरीज (UHID)",
    kpi_patients_sub: "ABHA लिंक डायरेक्टरी",
    kpi_opd: "आज की ओपीडी / प्रतीक्षारत",
    kpi_opd_sub: "Redis लाइव टोकन कतार",
    kpi_ipd: "आईपीडी भरे बेड",
    kpi_ipd_sub: "सक्रिय भर्ती मरीज",
    kpi_revenue: "संकलित राजस्व",
    kpi_revenue_sub: "Razorpay Route + बहीखाता",
    widget_title: "2-लाइन वेबसाइट बुकिंग विजेट",
    widget_desc: "किसी भी अस्पताल वेबसाइट पर पेस्ट करें:",
    enabled_packs: "सक्रिय स्पेशलिटी पैक",
    open_specialties: "10 स्पेशलिटी पैक खोलें",
    openapi_docs: "OpenAPI 3.0 दस्तावेज़",
  },
};

export function loadSavedLang() {
  try {
    const v = localStorage.getItem(STORAGE_KEY);
    return dict[v] ? v : "en";
  } catch {
    return "en";
  }
}

export function saveLang(code) {
  try {
    localStorage.setItem(STORAGE_KEY, code);
  } catch {}
}

export function t(lang, key) {
  return (dict[lang] && dict[lang][key]) || dict.en[key] || key;
}
