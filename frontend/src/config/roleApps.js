// Declarative Multi-Page Desktop App Navigation for EVERY Vaidya Nidhi role.
// Minimum 7-10+ real dedicated sidebar pages per role, grouped into collapsible sections.

const MY_SPACE = {
  group: "My Space",
  items: [
    { id: "my/attendance", icon: "🕒", label: "My Attendance", view: "myspace", props: { section: "my_attendance" } },
    { id: "my/leave", icon: "📅", label: "Apply Leave", view: "myspace", props: { section: "my_leave" } },
    { id: "my/slips", icon: "💵", label: "My Salary Slips", view: "myspace", props: { section: "my_slips" } },
    { id: "my/docs", icon: "📄", label: "Notices & My Docs", view: "myspace", props: { section: "my_docs" } },
  ],
};

const HR_GROUPS = [
  {
    group: "HR & Workforce",
    items: [
      { id: "hr/analytics", icon: "📈", label: "HR Analytics Charts", view: "dashboard" },
      { id: "hr/dashboard", icon: "📊", label: "HR Summary", view: "hr", props: { section: "dashboard" } },
      { id: "hr/employees", icon: "👥", label: "Staff Directory", view: "hr", props: { section: "employees" } },
      { id: "hr/attendance", icon: "✅", label: "Daily Attendance", view: "hr", props: { section: "attendance" } },
      { id: "hr/biometric", icon: "🖐️", label: "Biometric & Import", view: "hr", props: { section: "biometric" } },
      { id: "hr/grid", icon: "🗓️", label: "Monthly Grid (1-31)", view: "hr", props: { section: "monthly_grid" } },
    ],
  },
  {
    group: "Payroll & Compliance",
    items: [
      { id: "hr/payroll", icon: "💰", label: "Monthly Payroll Run", view: "hr", props: { section: "payroll" } },
      { id: "hr/history", icon: "📈", label: "Previous Salary History", view: "hrextras", props: { section: "history" } },
      { id: "hr/roster", icon: "📅", label: "Shift Roster Planner", view: "hrextras", props: { section: "roster" } },
      { id: "hr/holidays", icon: "🎉", label: "Holidays Calendar", view: "hrextras", props: { section: "holidays" } },
      { id: "hr/revisions", icon: "⬆️", label: "Salary Revisions", view: "hrextras", props: { section: "revisions" } },
      { id: "hr/badge", icon: "🪪", label: "Staff ID Badges", view: "hrextras", props: { section: "badge" } },
      { id: "hr/advances", icon: "🏦", label: "Advances & Bonus", view: "hr", props: { section: "advances" } },
      { id: "hr/leaves", icon: "🌴", label: "Leave Approvals", view: "hr", props: { section: "leaves" } },
      { id: "hr/documents", icon: "📑", label: "Staff Docs & Expiries", view: "hr", props: { section: "documents" } },
      { id: "hr/settings", icon: "⚙️", label: "Statutory & Rules", view: "hr", props: { section: "settings" } },
      { id: "hr/audit", icon: "🕵️", label: "Activity Audit Logs", view: "hrextras", props: { section: "audit" } },
    ],
  },
];

export const ROLE_APPS = {
  HR: [
    ...HR_GROUPS,
    {
      group: "Hospital Admin",
      items: [
        { id: "vendors", icon: "🧾", label: "Outsourced Vendors", view: "vendors" },
        { id: "compliance", icon: "🛡️", label: "Compliance Records", view: "compliance" },
        { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
        { id: "ops/notices", icon: "📢", label: "Staff Circulars", view: "hospitalops", props: { forcedTab: "notices" } },
      ],
    },
    MY_SPACE,
  ],

  CanteenStaff: [
    {
      group: "Daily Kitchen",
      items: [
        { id: "canteen/dashboard", icon: "📊", label: "Canteen Dashboard", view: "dashboard" },
        { id: "canteen/orders", icon: "🍲", label: "Live Kitchen Orders", view: "canteen", props: { forcedTab: "orders" } },
        { id: "canteen/diet", icon: "🛏️", label: "Ward Diet Sheet", view: "canteen", props: { forcedTab: "diet_sheet" } },
        { id: "canteen/menu", icon: "📋", label: "Menu & Rates", view: "canteen", props: { forcedTab: "menu" } },
        { id: "canteen/wastage", icon: "♻️", label: "Wastage Log", view: "extras", props: { mode: "wastage" } },
      ],
    },
    {
      group: "Stock & Orders",
      items: [
        { id: "canteen/inventory", icon: "🥬", label: "Groceries & Veg Stock", view: "canteen", props: { forcedTab: "inventory" } },
        { id: "canteen/purchases", icon: "🚚", label: "Supplier Orders", view: "canteen", props: { forcedTab: "purchases" } },
      ],
    },
    {
      group: "Money & Staff",
      items: [
        { id: "canteen/collections", icon: "💰", label: "Collections & Profit", view: "canteen", props: { forcedTab: "collections" } },
        { id: "canteen/staff", icon: "👨‍🍳", label: "Canteen Staff", view: "canteen", props: { forcedTab: "staff" } },
        { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
        { id: "canteen/payroll", icon: "🧾", label: "Canteen Payroll", view: "hr", props: { section: "payroll", unitScope: "Canteen" } },
        { id: "ops/helpdesk", icon: "🛠️", label: "Kitchen Helpdesk", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Dietitian: [
    {
      group: "Clinical Nutrition",
      items: [
        { id: "canteen/dashboard", icon: "📊", label: "Nutrition Dashboard", view: "dashboard" },
        { id: "canteen/diet", icon: "🛏️", label: "Ward Diet Sheet", view: "canteen", props: { forcedTab: "diet_sheet" } },
        { id: "ipd", icon: "🏥", label: "Admitted Patients", view: "ipd" },
        { id: "canteen/orders", icon: "🍲", label: "Meal Orders", view: "canteen", props: { forcedTab: "orders" } },
        { id: "canteen/menu", icon: "📋", label: "Diet Menu & Rates", view: "canteen", props: { forcedTab: "menu" } },
        { id: "canteen/collections", icon: "📈", label: "Collections & Profit", view: "canteen", props: { forcedTab: "collections" } },
        { id: "ops/helpdesk", icon: "🛠️", label: "Helpdesk", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Pharmacist: [
    {
      group: "Sales & Prescriptions",
      items: [
        { id: "pharmacy/dashboard", icon: "📊", label: "Pharmacy Dashboard", view: "dashboard" },
        { id: "pharmacy/orders", icon: "📝", label: "Orders & Prescriptions", view: "pharmacy", props: { forcedTab: "orders" } },
        { id: "pharmacy/indents", icon: "🏥", label: "Ward Requests", view: "pharmacy", props: { forcedTab: "indents" } },
        { id: "pharmacy/shortbook", icon: "📌", label: "Short-Book List", view: "extras", props: { mode: "shortbook" } },
        { id: "pharmacy/returns", icon: "↩️", label: "Sales Returns", view: "pharmacy", props: { forcedTab: "returns" } },
      ],
    },
    {
      group: "Stock & Suppliers",
      items: [
        { id: "pharmacy/stock", icon: "💊", label: "Medicine Stock", view: "pharmacy", props: { forcedTab: "stock" } },
        { id: "pharmacy/grn", icon: "📦", label: "Receive Bill (GRN)", view: "pharmacy", props: { forcedTab: "grn" } },
        { id: "pharmacy/pos", icon: "🚚", label: "Supplier Orders", view: "pharmacy", props: { forcedTab: "pos" } },
        { id: "pharmacy/transfers", icon: "🔄", label: "Sub-Store Transfer", view: "pharmacy", props: { forcedTab: "transfers" } },
      ],
    },
    {
      group: "Reports & Staff",
      items: [
        { id: "pharmacy/narcotics", icon: "🔒", label: "Controlled Drugs", view: "pharmacy", props: { forcedTab: "narcotics" } },
        { id: "pharmacy/gst", icon: "📑", label: "GST & Near-Expiry", view: "pharmacy", props: { forcedTab: "gst" } },
        { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
        { id: "settings", icon: "⚙️", label: "Store Settings", view: "tenant_settings" },
        { id: "onboarding", icon: "🚀", label: "Onboarding Guide", view: "onboarding" },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "plans", icon: "💎", label: "Store Plan & Upgrade", view: "plans" },
        { id: "pharmacy/payroll", icon: "💰", label: "Pharmacy Payroll", view: "hr", props: { section: "payroll", unitScope: "Pharmacy" } },
      ],
    },
    MY_SPACE,
  ],

  Doctor: [
    {
      group: "OPD & Consultation",
      items: [
        { id: "overview", icon: "📊", label: "Doctor Dashboard", view: "overview" },
        { id: "opd", icon: "🎫", label: "OPD Queue & Desk", view: "opd" },
        { id: "doctor/consult", icon: "🩺", label: "Consultation & Rx", view: "doctor_emr", props: { forcedTab: "consult" } },
        { id: "doctor/schedule", icon: "🗓️", label: "My Schedule & Leaves", view: "doctor_emr", props: { forcedTab: "schedule" } },
        { id: "doctor/templates", icon: "📋", label: "Rx Templates", view: "doctor_emr", props: { forcedTab: "templates" } },
      ],
    },
    {
      group: "IPD, OT & Diagnostics",
      items: [
        { id: "ipd", icon: "🛏️", label: "IPD Ward Rounds", view: "ipd" },
        { id: "ot_lis/ot", icon: "🔪", label: "Surgeries (OT)", view: "ot_lis", props: { forcedTab: "ot" } },
        { id: "doctor/consults", icon: "🤝", label: "Referrals", view: "doctor_emr", props: { forcedTab: "consults" } },
        { id: "specialties", icon: "🧩", label: "Specialty Packs", view: "specialties" },
      ],
    },
    MY_SPACE,
  ],

  LabTech: [
    {
      group: "Diagnostics & Lab",
      items: [
        { id: "overview", icon: "📊", label: "Lab Dashboard", view: "overview" },
        { id: "ot_lis/diag", icon: "🔬", label: "Samples & Results", view: "ot_lis", props: { forcedTab: "diag" } },
        { id: "ot_lis/cssd", icon: "♨️", label: "Sterilization (CSSD)", view: "ot_lis", props: { forcedTab: "cssd" } },
        { id: "blood_bank", icon: "🩸", label: "Blood Bank", view: "blood_bank" },
        { id: "specialties", icon: "🧪", label: "Lab Trend & QC", view: "specialties" },
        { id: "documents", icon: "📁", label: "Uploaded Reports", view: "documents" },
      ],
    },
    {
      group: "Lab Team",
      items: [
        { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
        { id: "settings", icon: "⚙️", label: "Lab Settings", view: "tenant_settings" },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "lab/attendance", icon: "✅", label: "Lab Attendance", view: "hr", props: { section: "attendance", unitScope: "Pathology" } },
        { id: "lab/payroll", icon: "💰", label: "Pathology Payroll", view: "hr", props: { section: "payroll", unitScope: "Pathology" } },
      ],
    },
    MY_SPACE,
  ],

  Nurse: [
    {
      group: "Ward Care",
      items: [
        { id: "overview", icon: "📊", label: "Ward Overview", view: "overview" },
        { id: "ipd", icon: "🛏️", label: "Admitted Patients", view: "ipd" },
        { id: "emergency", icon: "🚑", label: "Emergency & Triage", view: "emergency" },
        { id: "ot_lis/icu", icon: "❤️", label: "ICU Monitoring", view: "ot_lis", props: { forcedTab: "icu" } },
        { id: "ot_lis/ot", icon: "🔪", label: "OT Schedule", view: "ot_lis", props: { forcedTab: "ot" } },
        { id: "ot_lis/cssd", icon: "♨️", label: "CSSD Tray Requests", view: "ot_lis", props: { forcedTab: "cssd" } },
        { id: "pharmacy/indents", icon: "💊", label: "Ward Med Requests", view: "pharmacy", props: { forcedTab: "indents" } },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "ops/helpdesk", icon: "🛠️", label: "Ward Maintenance", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Billing: [
    {
      group: "Billing & Claims",
      items: [
        { id: "overview", icon: "📊", label: "Billing Dashboard", view: "overview" },
        { id: "billing/invoices", icon: "💳", label: "OPD & IPD Bills", view: "billing", props: { forcedTab: "invoices" } },
        { id: "billing/claims", icon: "🏦", label: "TPA & MJPJAY Claims", view: "billing", props: { forcedTab: "claims" } },
        { id: "billing/ledger", icon: "📒", label: "Accounts Book", view: "billing", props: { forcedTab: "ledger" } },
        { id: "billing/payouts", icon: "👨‍⚕️", label: "Doctor Share", view: "billing", props: { forcedTab: "payouts" } },
      ],
    },
    {
      group: "Finance & Reports",
      items: [
        { id: "mis", icon: "📈", label: "MIS & Profit Reports", view: "mis" },
        { id: "ipd", icon: "🛏️", label: "Admission Clearance", view: "ipd" },
        { id: "ops/vouchers", icon: "🧾", label: "Expense Vouchers", view: "hospitalops", props: { forcedTab: "vouchers" } },
      ],
    },
    MY_SPACE,
  ],

  Reception: [
    {
      group: "Front Desk",
      items: [
        { id: "overview", icon: "📊", label: "Reception Desk", view: "overview" },
        { id: "opd", icon: "🎫", label: "Register & OPD Queue", view: "opd" },
        { id: "emergency", icon: "🚑", label: "Emergency Quick Entry", view: "emergency" },
        { id: "ipd", icon: "🛏️", label: "Admissions & Beds", view: "ipd" },
        { id: "billing/invoices", icon: "💳", label: "Quick Bill & Deposit", view: "billing", props: { forcedTab: "invoices" } },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "ops/helpdesk", icon: "🎧", label: "Patient Feedback", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Security: [
    {
      group: "Gate & Security",
      items: [
        { id: "sec/dashboard", icon: "📊", label: "Security Dashboard", view: "dashboard" },
        { id: "sec/home", icon: "🚨", label: "Gate Duty Desk", view: "field_ops", props: { pageTitle: "Gate & Security Dashboard" } },
        { id: "sec/passes", icon: "🪪", label: "Visitor Passes", view: "field_ops", props: { focusCategory: "VisitorPass", pageTitle: "Visitor & Attendant Passes" } },
        { id: "sec/gatepass", icon: "🚪", label: "Discharge Gate-Pass", view: "field_ops", props: { focusCategory: "GatePassScan", pageTitle: "Discharge Gate-Pass Check" } },
        { id: "sec/nicu", icon: "👶", label: "Infant & NICU Match", view: "field_ops", props: { focusCategory: "NICUMatch", pageTitle: "Infant & Mother Barcode Check" } },
        { id: "sec/patrol", icon: "🔦", label: "Night Patrol Logs", view: "field_ops", props: { focusCategory: "PatrolCheckpoint", pageTitle: "Night Patrol Checkpoints" } },
        { id: "sec/ambulance", icon: "🚑", label: "Ambulance Log", view: "field_ops", props: { focusCategory: "AmbulanceLog", pageTitle: "Ambulance Entry / Exit Log" } },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "ops/helpdesk", icon: "🛠️", label: "Safety Complaints", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Housekeeping: [
    {
      group: "Cleaning & Waste",
      items: [
        { id: "hk/dashboard", icon: "📊", label: "Housekeeping Dashboard", view: "dashboard" },
        { id: "hk/home", icon: "🧹", label: "Housekeeping Desk", view: "field_ops", props: { pageTitle: "Cleaning & Bed Turnaround Desk" } },
        { id: "hk/beds", icon: "🛏️", label: "Beds to Clean", view: "field_ops", props: { focusCategory: "BedCleaned", pageTitle: "Mark Beds Cleaned & Ready" } },
        { id: "hk/hygiene", icon: "🧼", label: "ICU & Washroom Check", view: "field_ops", props: { focusCategory: "HygieneQR", pageTitle: "ICU & Washroom Hygiene Logs" } },
        { id: "hk/bmw", icon: "☣️", label: "Bio-Medical Waste", view: "field_ops", props: { focusCategory: "WastePickup", pageTitle: "Bio-Medical Waste Pickup" } },
        { id: "ops/helpdesk", icon: "🛠️", label: "Report Maintenance", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Phlebotomist: [
    {
      group: "Sample Collection",
      items: [
        { id: "ph/dashboard", icon: "📊", label: "Collection Dashboard", view: "dashboard" },
        { id: "ph/home", icon: "🧪", label: "Today's Pickups", view: "field_ops", props: { pageTitle: "Home Sample Pickup Desk" } },
        { id: "ph/collect", icon: "📦", label: "Sample Barcode Scan", view: "field_ops", props: { focusCategory: "HomeSampleScan", pageTitle: "Home Sample Collection" } },
        { id: "ph/dropoff", icon: "🏥", label: "Lab Dropoff", view: "field_ops", props: { focusCategory: "LabDropoff", pageTitle: "Drop Samples at Lab" } },
        { id: "ops/helpdesk", icon: "🛠️", label: "Helpdesk", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  AmbulanceDriver: [
    {
      group: "Ambulance Duty",
      items: [
        { id: "amb/dashboard", icon: "📊", label: "Fleet Dashboard", view: "dashboard" },
        { id: "amb/home", icon: "🚑", label: "Duty Desk", view: "field_ops", props: { pageTitle: "Ambulance Duty Dashboard" } },
        { id: "amb/dispatch", icon: "▶️", label: "Start Trip", view: "field_ops", props: { focusCategory: "AmbulanceDispatch", pageTitle: "Dispatch & Pickup Trip" } },
        { id: "amb/return", icon: "🏁", label: "End Trip & Fuel", view: "field_ops", props: { focusCategory: "AmbulanceReturn", pageTitle: "Complete Trip & Fuel Check" } },
        { id: "ops/helpdesk", icon: "🛠️", label: "Vehicle Issues", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  // External Referring GP — NO hospital revenue, NO MY_SPACE payroll!
  ReferringGP: [
    {
      group: "Referral Portal",
      items: [
        { id: "gp/dashboard", icon: "📊", label: "Referral Dashboard", view: "dashboard" },
        { id: "opd", icon: "🤝", label: "Refer Patient / Status", view: "opd" },
      ],
    },
  ],

  MRD: [
    {
      group: "Medical Records",
      items: [
        { id: "mrd/dashboard", icon: "📊", label: "MRD Dashboard", view: "dashboard" },
        { id: "ipd", icon: "🛏️", label: "Admissions Archive", view: "ipd" },
        { id: "compliance", icon: "🛡️", label: "Compliance Registers", view: "compliance" },
        { id: "documents", icon: "📁", label: "Documents Vault", view: "documents" },
        { id: "opsplus", icon: "🏥", label: "Licenses & Mortuary", view: "opsplus" },
      ],
    },
    MY_SPACE,
  ],

  BiomedicalEngineer: [
    {
      group: "Assets & Safety",
      items: [
        { id: "biomed/dashboard", icon: "📊", label: "Biomedical Dashboard", view: "dashboard" },
        { id: "hospitalops", icon: "🔧", label: "Equipment & AMC", view: "hospitalops", props: { forcedTab: "assets" } },
        { id: "opsplus", icon: "🏥", label: "MGPS / O₂ & Licenses", view: "opsplus" },
        { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
        { id: "ops/helpdesk", icon: "🛠️", label: "Maintenance Tickets", view: "hospitalops", props: { forcedTab: "helpdesk" } },
      ],
    },
    MY_SPACE,
  ],

  Patient: [
    {
      group: "My Health Locker",
      items: [
        { id: "patient/home", icon: "🏠", label: "My Health Home", view: "patient", props: { section: "home" } },
        { id: "patient/visits", icon: "🩺", label: "Past Visits & Rx", view: "patient", props: { section: "visits" } },
        { id: "patient/reports", icon: "🔬", label: "Lab & Scan Reports", view: "patient", props: { section: "reports" } },
        { id: "patient/vaccines", icon: "💉", label: "Vaccination Tracker", view: "patient", props: { section: "vaccines" } },
        { id: "patient/pills", icon: "💊", label: "Pill Reminders", view: "patient", props: { section: "pills" } },
        { id: "patient/abha", icon: "🪪", label: "Family ABHA Cards", view: "patient", props: { section: "abha" } },
        { id: "patient/bills", icon: "💳", label: "Bills & Help", view: "patient", props: { section: "bills" } },
      ],
    },
  ],
};

// Sibling roles inherit rich multi-page workspaces
ROLE_APPS.AssistantDoctor = ROLE_APPS.Doctor;
ROLE_APPS.Anesthetist = ROLE_APPS.Doctor;
ROLE_APPS.NursingHead = ROLE_APPS.Nurse;
ROLE_APPS.Physiotherapist = ROLE_APPS.Nurse;
ROLE_APPS.Radiologist = ROLE_APPS.LabTech;
ROLE_APPS.Cashier = ROLE_APPS.Billing;
ROLE_APPS.TPADesk = ROLE_APPS.Billing;
ROLE_APPS.Accountant = [
  ...ROLE_APPS.Billing.slice(0, 2),
  HR_GROUPS[1],
  MY_SPACE,
];
ROLE_APPS.StoreManager = [
  ...ROLE_APPS.Pharmacist.slice(0, 2),
  {
    group: "Central Stores",
    items: [
      { id: "stores/surgical", icon: "📦", label: "Surgical Store", view: "stores", props: { forcedTab: "Surgical" } },
      { id: "stores/linen", icon: "🧺", label: "Linen & Laundry", view: "stores", props: { forcedTab: "Linen" } },
      { id: "stores/movements", icon: "🔄", label: "Movement Log", view: "stores", props: { forcedTab: "movements" } },
      { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
      { id: "settings", icon: "⚙️", label: "Store Settings", view: "tenant_settings" },
    ],
  },
  MY_SPACE,
];
ROLE_APPS.Family = ROLE_APPS.Patient;

const ADMIN_GROUPS_CORE = [
  {
    group: "Executive",
    items: [
      { id: "overview", icon: "📊", label: "Hospital Dashboard", view: "overview" },
      { id: "mis", icon: "📈", label: "MIS & NABH Score", view: "mis" },
      { id: "incidents", icon: "⚠️", label: "NABH Safety Incidents", view: "parity", props: { section: "incidents" } },
      { id: "opsplus", icon: "🏥", label: "Command Center Plus", view: "opsplus" },
      { id: "hr/audit", icon: "🕵️", label: "Audit Logs", view: "hrextras", props: { section: "audit" } },
    ],
  },
  {
    group: "People & Money",
    items: [
      { id: "billing", icon: "💳", label: "Bills & TPA Claims", view: "billing" },
      { id: "tariffs", icon: "📋", label: "Tariff & Packages", view: "parity", props: { section: "tariffs" } },
      { id: "plans", icon: "💎", label: "Plans & Upgrade", view: "plans" },
      { id: "hr/payroll", icon: "💰", label: "HR & Payroll", view: "hr", props: { section: "payroll" } },
      { id: "hr/employees", icon: "👥", label: "Staff Directory", view: "hr", props: { section: "employees" } },
    ],
  },
  {
    group: "Hospital Setup",
    items: [
      { id: "users", icon: "🔑", label: "Roles & Sub-Roles", view: "users" },
      { id: "specialties", icon: "🧩", label: "Specialty Packs", view: "specialties" },
      { id: "settings", icon: "⚙️", label: "Hospital Settings", view: "tenant_settings" },
      { id: "onboarding", icon: "🚀", label: "Onboarding Guide", view: "onboarding" },
      { id: "fire_safety", icon: "🔥", label: "Fire Safety Alarm", view: "fire_safety" },
      { id: "branding", icon: "🎨", label: "Branding & Letterhead", view: "parity", props: { section: "branding" } },
      { id: "integrations", icon: "🔌", label: "Integrations & AI", view: "integrations" },
      { id: "kiosk", icon: "📱", label: "Lobby Kiosk Mode", view: "parity", props: { section: "kiosk" } },
    ],
  },
];

export const ADMIN_SWITCHER_ROUTES = [
  { id: "opd", label: "Front Desk & OPD", view: "opd", group: "Department App" },
  { id: "doctor/consult", label: "Doctor Desk & Rx", view: "doctor_emr", group: "Department App", props: { forcedTab: "consult" } },
  { id: "ipd", label: "Wards, Beds & IPD", view: "ipd", group: "Department App" },
  { id: "emergency", label: "Emergency & MLC", view: "emergency", group: "Department App" },
  { id: "ot_lis", label: "OT, ICU, Lab & CSSD", view: "ot_lis", group: "Department App" },
  { id: "blood_bank", label: "Blood Bank", view: "blood_bank", group: "Department App" },
  { id: "pharmacy", label: "Pharmacy & Store", view: "pharmacy", group: "Department App" },
  { id: "stores", label: "Central Stores & Linen", view: "stores", group: "Department App" },
  { id: "canteen", label: "Canteen & Diet", view: "canteen", group: "Department App" },
  { id: "hospitalops", label: "Assets & Operations", view: "hospitalops", group: "Department App" },
  { id: "opsplus", label: "Command Center Plus", view: "opsplus", group: "Department App" },
  { id: "vendors", label: "Outsourced Vendors", view: "vendors", group: "Department App" },
  { id: "compliance", label: "Compliance Records", view: "compliance", group: "Department App" },
  { id: "documents", label: "Documents Vault", view: "documents", group: "Department App" },
  { id: "hr/dashboard", label: "HR Summary", view: "hr", group: "HR & Payroll", props: { section: "dashboard" } },
  { id: "hr/attendance", label: "Daily Attendance", view: "hr", group: "HR & Payroll", props: { section: "attendance" } },
  { id: "hr/biometric", label: "Biometric & Import", view: "hr", group: "HR & Payroll", props: { section: "biometric" } },
  { id: "hr/grid", label: "Monthly Grid (1-31)", view: "hr", group: "HR & Payroll", props: { section: "monthly_grid" } },
  { id: "hr/history", label: "Previous Salary History", view: "hrextras", group: "HR & Payroll", props: { section: "history" } },
  { id: "hr/roster", label: "Shift Roster Planner", view: "hrextras", group: "HR & Payroll", props: { section: "roster" } },
  { id: "hr/holidays", label: "Holidays Calendar", view: "hrextras", group: "HR & Payroll", props: { section: "holidays" } },
  { id: "hr/revisions", label: "Salary Revisions", view: "hrextras", group: "HR & Payroll", props: { section: "revisions" } },
  { id: "hr/badge", label: "Staff ID Badges", view: "hrextras", group: "HR & Payroll", props: { section: "badge" } },
  { id: "hr/advances", label: "Advances & Bonus", view: "hr", group: "HR & Payroll", props: { section: "advances" } },
  { id: "hr/leaves", label: "Leave Approvals", view: "hr", group: "HR & Payroll", props: { section: "leaves" } },
  { id: "hr/documents", label: "Staff Docs & Expiries", view: "hr", group: "HR & Payroll", props: { section: "documents" } },
  { id: "hr/settings", label: "Statutory & Rules", view: "hr", group: "HR & Payroll", props: { section: "settings" } },
];

// Hospital Admin & MedSup keep MY_SPACE; SuperAdmin gets a PURE SaaS Platform sidebar!
ROLE_APPS.HospitalAdmin = [...ADMIN_GROUPS_CORE, MY_SPACE];
ROLE_APPS.MedicalSuperintendent = [...ADMIN_GROUPS_CORE, MY_SPACE];
ROLE_APPS.SuperAdmin = [
  {
    group: "SaaS Platform",
    items: [
      { id: "superadmin", icon: "🏢", label: "Hospitals & Licenses", view: "superadmin", props: { tab: "subs" } },
      { id: "superadmin/requests", icon: "🧩", label: "Specialty Requests", view: "superadmin", props: { tab: "requests" } },
      { id: "superadmin/plans", icon: "💎", label: "Plans & Pricing", view: "superadmin", props: { tab: "plans" } },
      { id: "superadmin/payments", icon: "💳", label: "Upgrade Payments", view: "superadmin", props: { tab: "payments" } },
      { id: "superadmin/health", icon: "📡", label: "Health & Broadcast", view: "superadmin", props: { tab: "health" } },
    ],
  },
  {
    group: "Platform Governance",
    items: [
      { id: "users", icon: "🔑", label: "Users Across Tenants", view: "users" },
      { id: "integrations", icon: "🔌", label: "Integrations & AI", view: "integrations" },
      { id: "hr/audit", icon: "🕵️", label: "Activity Audit Logs", view: "hrextras", props: { section: "audit" } },
    ],
  },
];

export function getRoleGroups(role) {
  return ROLE_APPS[role] || [
    { group: "Hospital", items: [{ id: "overview", icon: "📊", label: "Dashboard", view: "overview" }] },
    MY_SPACE,
  ];
}

export function flattenRoleItems(role) {
  const groups = getRoleGroups(role);
  const out = [];
  for (const g of groups) {
    for (const item of g.items) {
      out.push({ ...item, group: g.group });
    }
  }
  if (role === "HospitalAdmin" || role === "MedicalSuperintendent") {
    for (const extra of ADMIN_SWITCHER_ROUTES) {
      if (!out.some((i) => i.id === extra.id)) {
        out.push(extra);
      }
    }
  }
  return out;
}
