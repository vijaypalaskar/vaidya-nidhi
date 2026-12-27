import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/fcm_service.dart';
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
  String _qrHospital = 'Scan reception QR to lock into Endoworld / Khandagle live queue.';

  @override
  void initState() {
    super.initState();
    _load();
    FcmService.initAndRegister(api: widget.api, token: widget.session.token, appFlavor: 'consumer');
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
            Card(
              child: ListTile(
                leading: const Icon(Icons.verified_user, color: AppTheme.teal),
                title: Text(widget.session.fullName),
                subtitle: Text('ABHA Health Locker · ${widget.session.tenantName}'),
              ),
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
      Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Card(child: Padding(padding: const EdgeInsets.all(16), child: Text(_qrHospital))),
            const SizedBox(height: 12),
            FilledButton.icon(
              onPressed: _openLiveScanner,
              icon: const Icon(Icons.camera_alt_outlined),
              label: const Text('Open Live Camera QR Scanner'),
            ),
            const SizedBox(height: 8),
            OutlinedButton.icon(
              onPressed: () => _simulateQR('endoworld'),
              icon: const Icon(Icons.qr_code_scanner),
              label: const Text('Scan Demo QR: Endoworld Hospital'),
            ),
            const SizedBox(height: 8),
            OutlinedButton.icon(
              onPressed: () => _simulateQR('khandagle'),
              icon: const Icon(Icons.qr_code_scanner),
              label: const Text('Scan Demo QR: Khandagle Hospital'),
            ),
          ],
        ),
      ),
      ListView(
        padding: const EdgeInsets.all(16),
        children: const [
          Card(child: ListTile(leading: Icon(Icons.vaccines), title: Text('Vaccination Tracker'), subtitle: Text('Next reminder synced via WhatsApp Bot'))),
          Card(child: ListTile(leading: Icon(Icons.medication), title: Text('Pill Reminders'), subtitle: Text('Daily morning/evening dose alerts via FCM'))),
          Card(child: ListTile(leading: Icon(Icons.badge_outlined), title: Text('Family ABHA Cards'), subtitle: Text('Consent-based ABDM M1/M2/M3 sharing'))),
        ],
      ),
    ];

    return Scaffold(
      appBar: AppBar(
        title: const Text('Health Locker'),
        actions: [
          IconButton(onPressed: AppTheme.toggle, icon: const Icon(Icons.brightness_6_outlined)),
          IconButton(onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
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
