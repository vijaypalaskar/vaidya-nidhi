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
    vendors: "Outsourced Vendors",
    compliance: "NABH & ABDM",
    documents: "Documents Vault",
    integrations: "Integrations & AI",
    specialties: "10 Specialty Packs",
    superadmin: "SaaS Control Plane",
    offline: "Offline Edge Mode",
    online: "Live Sync",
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
    vendors: "आउटसोर्स कंत्राटदार",
    compliance: "एनएबीएच व एबीडीएम",
    documents: "दस्तऐवज तिजोरी",
    integrations: "एकीकरण व एआय",
    specialties: "१० स्पेशॅलिटी पॅक्स",
    superadmin: "सुपर-अॅडमिन पॅनल",
    offline: "ऑफलाइन मोड",
    online: "लाइव्ह सिंक",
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
    vendors: "आउटसोर्स ठेकेदार",
    compliance: "एनएबीएच व एबीडीएम",
    documents: "दस्तावेज़ वॉल्ट",
    integrations: "एकीकरण व एआई",
    specialties: "10 स्पेशलिटी पैक",
    superadmin: "सुपर-एडमिन पैनल",
    offline: "ऑफलाइन मोड",
    online: "लाइव सिंक",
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
