const STORAGE_KEY = "vn_lang";

export const languages = [
  { code: "en", label: "EN" },
  { code: "mr", label: "मराठी" },
  { code: "hi", label: "हिंदी" },
];

export const dict = {
  en: {
    brand_sub: "Hospital Care & Management",
    sign_in: "Sign in",
    sign_out: "Sign out",
    overview: "Dashboard",
    opd: "OPD & Queue",
    doctor_emr: "Doctor Desk",
    ipd: "Wards & Beds",
    ot_lis: "Surgery, ICU & Lab",
    pharmacy: "Pharmacy & Stock",
    billing: "Billing & Insurance",
    canteen: "Canteen & Diet",
    field_ops: "My Duty Desk",
    hospitalops: "Facility & Helpdesk",
    vendors: "Staff Contractors",
    cmd_k: "Search",
    compliance: "Quality & Compliance",
    documents: "Documents",
    users: "Staff & Access",
    integrations: "Settings & AI",
    specialties: "Specialty Departments",
    superadmin: "Hospital Setup",
    offline: "Offline",
    online: "Live",
    kpi_patients: "Registered Patients",
    kpi_patients_sub: "Active patient records",
    kpi_opd: "OPD Today / Waiting",
    kpi_opd_sub: "Live waiting queue",
    kpi_ipd: "Beds Occupied",
    kpi_ipd_sub: "patients admitted",
    kpi_revenue: "Payments Collected",
    kpi_revenue_sub: "Cash, UPI, Card & Insurance",
    widget_title: "Hospital Quick Actions",
    widget_desc: "Jump directly to everyday hospital tasks or share the booking link with your website team.",
    enabled_packs: "Active Specialty Departments",
    open_specialties: "View Departments",
    openapi_docs: "Technical Docs",
  },
  mr: {
    brand_sub: "रुग्णालय सेवा व व्यवस्थापन",
    sign_in: "लॉग इन",
    sign_out: "बाहेर पडा",
    overview: "डॅशबोर्ड",
    opd: "ओपीडी व रांग",
    doctor_emr: "डॉक्टर कक्ष",
    ipd: "वॉर्ड व बेड",
    ot_lis: "शस्त्रक्रिया, आयसीयू व लॅब",
    pharmacy: "फार्मसी व औषधे",
    billing: "बिलिंग व विमा",
    canteen: "कँटीन व आहार",
    field_ops: "माझे कर्तव्य",
    hospitalops: "सुविधा व तक्रार कक्ष",
    vendors: "कंत्राटदार सेवा",
    cmd_k: "शोधा",
    compliance: "गुणवत्ता व नियम",
    documents: "दस्तऐवज",
    users: "कर्मचारी व अधिकार",
    integrations: "सेटिंग्ज व एआय",
    specialties: "विशेष विभाग",
    superadmin: "रुग्णालय सेटअप",
    offline: "ऑफलाइन",
    online: "सुरू",
    kpi_patients: "नोंदणीकृत रुग्ण",
    kpi_patients_sub: "सक्रिय रुग्ण यादी",
    kpi_opd: "आजची ओपीडी / प्रतीक्षेत",
    kpi_opd_sub: "सध्याची रांग",
    kpi_ipd: "भरलेले बेड",
    kpi_ipd_sub: "दाखल रुग्ण",
    kpi_revenue: "जमा रक्कम",
    kpi_revenue_sub: "रोख, यूपीआय व विमा",
    widget_title: "जलद कामे",
    widget_desc: "दैनंदिन रुग्णालय कामांसाठी थेट शॉर्टकट वापरा.",
    enabled_packs: "सक्रिय विशेष विभाग",
    open_specialties: "विभाग पहा",
    openapi_docs: "तांत्रिक माहिती",
  },
  hi: {
    brand_sub: "अस्पताल सेवा और प्रबंधन",
    sign_in: "लॉग इन",
    sign_out: "बाहर निकलें",
    overview: "डैशबोर्ड",
    opd: "ओपीडी और कतार",
    doctor_emr: "डॉक्टर डेस्क",
    ipd: "वार्ड और बेड",
    ot_lis: "सर्जरी, आईसीयू और लैब",
    pharmacy: "फार्मेसी और दवाइयाँ",
    billing: "बिलिंग और बीमा",
    canteen: "कैंटीन और आहार",
    field_ops: "मेरी ड्यूटी",
    hospitalops: "सुविधा और हेल्पडेस्क",
    vendors: "ठेकेदार सेवाएँ",
    cmd_k: "खोजें",
    compliance: "गुणवत्ता और नियम",
    documents: "दस्तावेज़",
    users: "स्टाफ और अधिकार",
    integrations: "सेटिंग्स और एआई",
    specialties: "विशेष विभाग",
    superadmin: "अस्पताल सेटअप",
    offline: "ऑफलाइन",
    online: "चालू",
    kpi_patients: "पंजीकृत मरीज",
    kpi_patients_sub: "सक्रिय मरीज रिकॉर्ड",
    kpi_opd: "आज की ओपीडी / प्रतीक्षारत",
    kpi_opd_sub: "लाइव कतार",
    kpi_ipd: "भरे हुए बेड",
    kpi_ipd_sub: "भर्ती मरीज",
    kpi_revenue: "कुल जमा राशि",
    kpi_revenue_sub: "नकद, यूपीआई और बीमा",
    widget_title: "त्वरित कार्य",
    widget_desc: "दैनिक अस्पताल कार्यों के लिए सीधे शॉर्टकट चुनें।",
    enabled_packs: "सक्रिय विशेष विभाग",
    open_specialties: "विभाग देखें",
    openapi_docs: "तकनीकी दस्तावेज़",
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
