import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'package:share_plus/share_plus.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/change_password_dialog.dart';
import 'core/fcm_service.dart';
import 'core/payment_service.dart';
import 'core/shared_login.dart';

void main() => runApp(const ConsumerPlatformApp());

class ConsumerPlatformApp extends StatefulWidget {
  const ConsumerPlatformApp({super.key});

  @override
  State<ConsumerPlatformApp> createState() => _ConsumerPlatformAppState();
}

class _ConsumerPlatformAppState extends State<ConsumerPlatformApp> {
  final _api = ApiClient();
  Session? _session;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: AppTheme.mode,
      builder: (_, mode, __) => MaterialApp(
        title: 'Vaidya Nidhi Health Locker',
        debugShowCheckedModeBanner: false,
        theme: AppTheme.light(),
        darkTheme: AppTheme.dark(),
        themeMode: mode,
        home: _session == null
            ? SharedLoginScreen(
                appTitle: 'Vaidya Nidhi — Patient',
                subtitle: 'Universal Family Health Locker, QR Hospital Mode & ABHA PHR',
                defaultUsername: 'patient.demo',
                api: _api,
                onSignedIn: (s) => setState(() => _session = s),
              )
            : _ConsumerHome(
                session: _session!,
                api: _api,
                onSignOut: () => setState(() => _session = null),
              ),
      ),
    );
  }
}

class _ConsumerHome extends StatefulWidget {
  const _ConsumerHome({required this.session, required this.api, required this.onSignOut});
  final Session session;
  final ApiClient api;
  final VoidCallback onSignOut;

  @override
  State<_ConsumerHome> createState() => _ConsumerHomeState();
}

class _ConsumerHomeState extends State<_ConsumerHome> {
  int _tab = 0;
  List<dynamic> _locker = [];
  List<dynamic> _careItems = [];
  String _qrHospital = 'Scan reception QR to lock into Endoworld / Khandagle live queue.';
  PaymentService? _payments;

  @override
  void initState() {
    super.initState();
    _load();
    FcmService.initAndRegister(api: widget.api, token: widget.session.token, appFlavor: 'consumer');
    _payments = PaymentService(
      onSuccess: (r) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Payment successful: ${r.paymentId}')));
      },
      onError: (e) {
        if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Payment cancelled/failed: ${e.message}')));
      },
    );
  }

  @override
  void dispose() {
    _payments?.dispose();
    super.dispose();
  }

  Future<void> _openLiveScanner() async {
    final code = await showModalBottomSheet<String>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => SizedBox(
        height: 420,
        child: Column(
          children: [
            const ListTile(title: Text('Scan Hospital Reception QR'), subtitle: Text('Points to hospital slug (e.g. endoworld)')),
            Expanded(
              child: MobileScanner(
                onDetect: (capture) {
                  final raw = capture.barcodes.firstOrNull?.rawValue;
                  if (raw != null && raw.isNotEmpty) {
                    Navigator.of(ctx).pop(raw);
                  }
                },
              ),
            ),
          ],
        ),
      ),
    );
    if (code != null && code.isNotEmpty) {
      final slug = code.trim().toLowerCase().replaceAll(RegExp(r'[^a-z0-9-]'), '');
      await _simulateQR(slug.isEmpty ? 'endoworld' : slug);
    }
  }

  Future<void> _load() async {
    try {
      final data = await widget.api.get('/api/mobile/consumer/locker', token: widget.session.token);
      if (mounted) setState(() => _locker = data as List<dynamic>);
    } catch (_) {}
    try {
      final care = await widget.api.get('/api/mobile/consumer/care-items', token: widget.session.token);
      if (mounted) setState(() => _careItems = care as List<dynamic>);
    } catch (_) {}
  }

  Future<void> _addCareItemDialog(String kind) async {
    final titleCtrl = TextEditingController();
    final memberCtrl = TextEditingController(text: 'Self');
    final schedCtrl = TextEditingController();
    final saved = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text('Add $kind'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(controller: memberCtrl, decoration: const InputDecoration(labelText: 'Family Member')),
            TextField(controller: titleCtrl, decoration: InputDecoration(labelText: kind == 'ABHACard' ? 'ABHA Number' : 'Title')),
            TextField(controller: schedCtrl, decoration: InputDecoration(labelText: kind == 'PillReminder' ? 'Schedule (e.g. 8 AM / 8 PM)' : 'Notes / Due Date')),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
          FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Save')),
        ],
      ),
    );
    if (saved == true && titleCtrl.text.trim().isNotEmpty) {
      await widget.api.post(
        '/api/mobile/consumer/care-items',
        {
          'kind': kind,
          'member_name': memberCtrl.text.trim(),
          'title': titleCtrl.text.trim(),
          'schedule_info': schedCtrl.text.trim(),
        },
        token: widget.session.token,
      );
      _load();
    }
  }

  Future<void> _completeCareItem(dynamic id) async {
    await widget.api.patch('/api/mobile/consumer/care-items/$id', {'status': 'Completed'}, token: widget.session.token);
    _load();
  }

  Future<void> _deleteCareItem(dynamic id) async {
    await widget.api.delete('/api/mobile/consumer/care-items/$id', token: widget.session.token);
    _load();
  }

  Future<void> _bookOpdDialog() async {
    final nameCtrl = TextEditingController(text: widget.session.fullName);
    final phoneCtrl = TextEditingController(text: '9822001122');
    final complaintCtrl = TextEditingController();
    String slug = widget.session.tenantSlug.isNotEmpty ? widget.session.tenantSlug : 'endoworld';

    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDlg) => AlertDialog(
          title: const Text('Book OPD Appointment'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: slug == 'khandagle' ? 'khandagle' : 'endoworld',
                  decoration: const InputDecoration(labelText: 'Hospital'),
                  items: const [
                    DropdownMenuItem(value: 'endoworld', child: Text('Endoworld Hospital')),
                    DropdownMenuItem(value: 'khandagle', child: Text('Khandagle Hospital & Maternity')),
                  ],
                  onChanged: (v) => setDlg(() => slug = v ?? 'endoworld'),
                ),
                const SizedBox(height: 10),
                TextField(controller: nameCtrl, decoration: const InputDecoration(labelText: 'Patient Name')),
                const SizedBox(height: 10),
                TextField(controller: phoneCtrl, keyboardType: TextInputType.phone, decoration: const InputDecoration(labelText: 'Mobile Number')),
                const SizedBox(height: 10),
                TextField(controller: complaintCtrl, decoration: const InputDecoration(labelText: 'Reason / Symptoms')),
              ],
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
            FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Book Slot')),
          ],
        ),
      ),
    );
    if (ok == true && nameCtrl.text.trim().isNotEmpty && phoneCtrl.text.trim().isNotEmpty) {
      try {
        final res = await widget.api.post(
          '/api/public/hospitals/$slug/book',
          {
            'patient_name': nameCtrl.text.trim(),
            'phone': phoneCtrl.text.trim(),
            'chief_complaint': complaintCtrl.text.trim().isEmpty ? 'General Consultation' : complaintCtrl.text.trim(),
            'channel': 'MobileApp',
          },
          token: widget.session.token,
        ) as Map<String, dynamic>;
        if (mounted) {
          final tok = res['token_number'] ?? res['token'] ?? 'Confirmed';
          ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('OPD Booked! Token: $tok ($slug)')));
        }
        _simulateQR(slug);
      } catch (_) {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Could not book appointment right now.')));
        }
      }
    }
    nameCtrl.dispose();
    phoneCtrl.dispose();
    complaintCtrl.dispose();
  }

  Future<void> _simulateQR(String slug) async {
    try {
      final info = await widget.api.get('/api/mobile/consumer/hospital/$slug', token: widget.session.token) as Map<String, dynamic>;
      if (mounted) {
        setState(() => _qrHospital = '${info['name']} (${info['city']}) · Live waiting: ${info['live_waiting']}');
      }
    } catch (e) {
      if (mounted) setState(() => _qrHospital = 'Could not load hospital: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final pages = [
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Container(
              padding: const EdgeInsets.all(16),
              margin: const EdgeInsets.only(bottom: 12),
              decoration: BoxDecoration(
                gradient: const LinearGradient(
                  colors: [AppTheme.slate, AppTheme.teal],
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                ),
                borderRadius: BorderRadius.circular(16),
              ),
              child: Row(
                children: [
                  CircleAvatar(
                    radius: 22,
                    backgroundColor: Colors.white.withValues(alpha: 0.16),
                    child: const Icon(Icons.verified_user, color: Colors.white),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(widget.session.fullName, style: const TextStyle(color: Colors.white, fontSize: 16, fontWeight: FontWeight.w700)),
                        const SizedBox(height: 2),
                        Text('ABHA Health Locker · ${widget.session.tenantName}', style: const TextStyle(color: Colors.white70, fontSize: 12.5)),
                      ],
                    ),
                  ),
                ],
              ),
            ),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                FilledButton.icon(
                  onPressed: _bookOpdDialog,
                  icon: const Icon(Icons.event_available, size: 18),
                  label: const Text('Book OPD Slot'),
                ),
                OutlinedButton.icon(
                  onPressed: () => Share.share(
                    'Vaidya Nidhi Health Locker Summary for ${widget.session.fullName}: ${widget.api.baseUrl}/api/pdf/sample/health-locker',
                  ),
                  icon: const Icon(Icons.picture_as_pdf_outlined, size: 18),
                  label: const Text('Share Summary PDF'),
                ),
              ],
            ),
            const SizedBox(height: 10),
            if (_locker.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('Your chronological prescriptions, lab reports, discharge summaries, and vaccination records across Endoworld & Khandagle will appear here.'),
                ),
              ),
            for (final item in _locker)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.description_outlined),
                  title: Text(item['title']?.toString() ?? 'Record'),
                  subtitle: Text('${item['hospital_name']} · ${item['record_type']}'),
                ),
              ),
          ],
        ),
      ),
      ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Icon(Icons.qr_code_2, color: AppTheme.teal, size: 28),
                  const SizedBox(width: 12),
                  Expanded(child: Text(_qrHospital, style: const TextStyle(fontSize: 13.5))),
                ],
              ),
            ),
          ),
          const SizedBox(height: 8),
          FilledButton.icon(
            onPressed: _openLiveScanner,
            icon: const Icon(Icons.camera_alt_outlined),
            label: const Text('Open Live Camera QR Scanner'),
          ),
          const SizedBox(height: 10),
          OutlinedButton.icon(
            onPressed: () => _simulateQR('endoworld'),
            icon: const Icon(Icons.qr_code_scanner),
            label: const Text('Scan Demo QR: Endoworld Hospital'),
          ),
          const SizedBox(height: 10),
          OutlinedButton.icon(
            onPressed: () => _simulateQR('khandagle'),
            icon: const Icon(Icons.qr_code_scanner),
            label: const Text('Scan Demo QR: Khandagle Hospital'),
          ),
        ],
      ),
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                FilledButton.icon(onPressed: () => _addCareItemDialog('Vaccine'), icon: const Icon(Icons.vaccines, size: 18), label: const Text('Add Vaccine')),
                FilledButton.tonalIcon(onPressed: () => _addCareItemDialog('PillReminder'), icon: const Icon(Icons.medication, size: 18), label: const Text('Pill Reminder')),
                OutlinedButton.icon(onPressed: () => _addCareItemDialog('ABHACard'), icon: const Icon(Icons.badge_outlined, size: 18), label: const Text('ABHA Card')),
              ],
            ),
            const SizedBox(height: 12),
            if (_careItems.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('No care trackers yet. Tap Vaccine, Pill, or ABHA above to store synced family records.'),
                ),
              ),
            for (final c in _careItems)
              Card(
                child: ListTile(
                  leading: Icon(
                    c['kind'] == 'Vaccine'
                        ? Icons.vaccines
                        : c['kind'] == 'PillReminder'
                            ? Icons.medication
                            : Icons.badge_outlined,
                    color: c['status'] == 'Completed' ? Colors.green : AppTheme.teal,
                  ),
                  title: Text('${c['title']} (${c['member_name']})'),
                  subtitle: Text('${c['kind']} · ${c['schedule_info']} · ${c['status']}'),
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (c['status'] != 'Completed')
                        IconButton(icon: const Icon(Icons.check_circle_outline), onPressed: () => _completeCareItem(c['id'])),
                      IconButton(icon: const Icon(Icons.delete_outline), onPressed: () => _deleteCareItem(c['id'])),
                    ],
                  ),
                ),
              ),
            const SizedBox(height: 10),
            Card(
              child: ListTile(
                leading: const Icon(Icons.payment, color: AppTheme.teal),
                title: const Text('Quick Consultation Payment'),
                subtitle: const Text('Razorpay Route direct bank settlement'),
                trailing: FilledButton(
                  onPressed: () {
                    ScaffoldMessenger.of(context).showSnackBar(
                      const SnackBar(content: Text('Create an OPD invoice via Reception/Booking to launch live Razorpay Route order.')),
                    );
                  },
                  child: const Text('Pay'),
                ),
              ),
            ),
          ],
        ),
      ),
    ];

    return Scaffold(
      appBar: AppBar(
        title: const Text('Health Locker'),
        actions: [
          IconButton(
            tooltip: 'Change password',
            onPressed: () => showChangePasswordDialog(context, api: widget.api, token: widget.session.token),
            icon: const Icon(Icons.key_outlined),
          ),
          IconButton(tooltip: 'Switch theme', onPressed: AppTheme.toggle, icon: const Icon(Icons.brightness_6_outlined)),
          IconButton(tooltip: 'Sign out', onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
        ],
      ),
      body: pages[_tab],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.folder_shared_outlined), label: 'Locker'),
          NavigationDestination(icon: Icon(Icons.qr_code_2), label: 'Hospital QR'),
          NavigationDestination(icon: Icon(Icons.favorite_outline), label: 'ABHA & Care'),
        ],
      ),
    );
  }
}
