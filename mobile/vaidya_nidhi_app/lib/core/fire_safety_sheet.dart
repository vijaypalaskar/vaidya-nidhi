import 'package:flutter/material.dart';
import 'api_client.dart';
import 'app_theme.dart';

/// High-contrast emergency banner shown when an active Code Red fire alarm exists.
class FireSafetyBanner extends StatelessWidget {
  const FireSafetyBanner({
    super.key,
    required this.activeAlarms,
    required this.onTap,
  });

  final List<dynamic> activeAlarms;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    if (activeAlarms.isEmpty) return const SizedBox.shrink();
    final first = activeAlarms.first as Map<dynamic, dynamic>;
    final extra = activeAlarms.length > 1 ? ' (+${activeAlarms.length - 1} more)' : '';
    return Material(
      color: AppTheme.danger,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 9),
          child: Row(
            children: [
              const Icon(Icons.local_fire_department, color: Colors.white, size: 18),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'CODE RED: ${first['zone_name'] ?? 'Zone'} (${first['floor_label'] ?? ''}) [${first['severity'] ?? 'Emergency'}]$extra',
                  style: const TextStyle(color: Colors.white, fontWeight: FontWeight.w700, fontSize: 12.5),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              const SizedBox(width: 6),
              const Text('OPEN →', style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800, fontSize: 11.5)),
            ],
          ),
        ),
      ),
    );
  }
}

/// Interactive Code Red Fire Safety Alarm & Equipment status sheet synced with /api/ops/fire-safety/*.
Future<void> showFireSafetySheet(
  BuildContext context, {
  required ApiClient api,
  required Session session,
  required ValueChanged<List<dynamic>> onAlarmsChanged,
}) async {
  await showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    builder: (ctx) => _FireSafetySheetBody(
      api: api,
      session: session,
      onAlarmsChanged: onAlarmsChanged,
    ),
  );
}

class _FireSafetySheetBody extends StatefulWidget {
  const _FireSafetySheetBody({
    required this.api,
    required this.session,
    required this.onAlarmsChanged,
  });

  final ApiClient api;
  final Session session;
  final ValueChanged<List<dynamic>> onAlarmsChanged;

  @override
  State<_FireSafetySheetBody> createState() => _FireSafetySheetBodyState();
}

class _FireSafetySheetBodyState extends State<_FireSafetySheetBody> {
  bool _loading = true;
  bool _submitting = false;
  List<dynamic> _active = [];
  List<dynamic> _equipment = [];
  final _zoneCtrl = TextEditingController();
  final _descCtrl = TextEditingController();
  String _floor = 'Ground Floor';
  String _severity = 'Emergency';

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _zoneCtrl.dispose();
    _descCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final res = await widget.api.get('/api/ops/fire-safety/summary', token: widget.session.token);
      if (res is Map && mounted) {
        final act = (res['active_alarms'] as List<dynamic>?) ?? [];
        setState(() {
          _active = act;
          _equipment = (res['equipment'] as List<dynamic>?) ?? [];
        });
        widget.onAlarmsChanged(act);
      }
    } catch (_) {
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _trigger() async {
    if (_zoneCtrl.text.trim().isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Enter affected zone / department')));
      return;
    }
    setState(() => _submitting = true);
    try {
      await widget.api.post(
        '/api/ops/fire-safety/alarms',
        {
          'zone_name': _zoneCtrl.text.trim(),
          'floor_label': _floor,
          'severity': _severity,
          'trigger_source': _severity == 'Drill' ? 'MockDrill' : 'ManualSOS',
          'description': _descCtrl.text.trim(),
        },
        token: widget.session.token,
      );
      _zoneCtrl.clear();
      _descCtrl.clear();
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Code Red alarm broadcasted to all staff!')));
      }
      await _load();
    } catch (_) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Could not trigger alarm')));
      }
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  Future<void> _updateAlarm(dynamic id, String status) async {
    try {
      await widget.api.patch('/api/ops/fire-safety/alarms/$id', {'status': status}, token: widget.session.token);
      await _load();
    } catch (_) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Action requires authorized safety/admin role')));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return DraggableScrollableSheet(
      expand: false,
      initialChildSize: 0.78,
      maxChildSize: 0.94,
      builder: (_, ctrl) => ListView(
        controller: ctrl,
        padding: const EdgeInsets.all(18),
        children: [
          Row(
            children: [
              const Icon(Icons.local_fire_department, color: AppTheme.danger, size: 24),
              const SizedBox(width: 8),
              const Expanded(
                child: Text('Fire Safety Alarm (Code Red)', style: TextStyle(fontSize: 17, fontWeight: FontWeight.w800)),
              ),
              IconButton(onPressed: () => Navigator.pop(context), icon: const Icon(Icons.close)),
            ],
          ),
          if (_loading) const LinearProgressIndicator(minHeight: 2),
          const SizedBox(height: 10),
          if (_active.isNotEmpty) ...[
            const Text('Active Alarms', style: TextStyle(fontWeight: FontWeight.w700, color: AppTheme.danger)),
            const SizedBox(height: 6),
            for (final a in _active)
              Card(
                color: AppTheme.danger.withValues(alpha: 0.08),
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('${a['alarm_code']} · ${a['zone_name']} (${a['floor_label']})', style: const TextStyle(fontWeight: FontWeight.w700)),
                      Text('${a['severity']} · ${a['status']} · by ${a['triggered_by']}', style: const TextStyle(fontSize: 12)),
                      const SizedBox(height: 8),
                      Wrap(
                        spacing: 8,
                        children: [
                          if (a['status'] == 'Active')
                            OutlinedButton(
                              onPressed: () => _updateAlarm(a['id'], 'Acknowledged'),
                              child: const Text('Acknowledge'),
                            ),
                          FilledButton(
                            onPressed: () => _updateAlarm(a['id'], 'Cleared'),
                            child: const Text('All Clear'),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
            const SizedBox(height: 12),
          ],
          const Text('Trigger Code Red Alarm', style: TextStyle(fontWeight: FontWeight.w700)),
          const SizedBox(height: 8),
          TextField(
            controller: _zoneCtrl,
            decoration: const InputDecoration(labelText: 'Zone / Department (e.g. OT, ICU, Pharmacy)'),
          ),
          const SizedBox(height: 8),
          Row(
            children: [
              Expanded(
                child: DropdownButtonFormField<String>(
                  initialValue: _floor,
                  decoration: const InputDecoration(labelText: 'Floor'),
                  items: const [
                    DropdownMenuItem(value: 'Basement', child: Text('Basement')),
                    DropdownMenuItem(value: 'Ground Floor', child: Text('Ground Floor')),
                    DropdownMenuItem(value: '1st Floor', child: Text('1st Floor')),
                    DropdownMenuItem(value: '2nd Floor', child: Text('2nd Floor')),
                    DropdownMenuItem(value: '3rd Floor', child: Text('3rd Floor')),
                  ],
                  onChanged: (v) => setState(() => _floor = v ?? 'Ground Floor'),
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: DropdownButtonFormField<String>(
                  initialValue: _severity,
                  decoration: const InputDecoration(labelText: 'Severity'),
                  items: const [
                    DropdownMenuItem(value: 'Emergency', child: Text('Emergency')),
                    DropdownMenuItem(value: 'Warning', child: Text('Warning')),
                    DropdownMenuItem(value: 'Drill', child: Text('Drill')),
                  ],
                  onChanged: (v) => setState(() => _severity = v ?? 'Emergency'),
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          TextField(
            controller: _descCtrl,
            maxLines: 2,
            decoration: const InputDecoration(labelText: 'Details / exact location'),
          ),
          const SizedBox(height: 10),
          FilledButton.icon(
            style: FilledButton.styleFrom(backgroundColor: AppTheme.danger),
            onPressed: _submitting ? null : _trigger,
            icon: const Icon(Icons.warning_amber_rounded),
            label: Text(_submitting ? 'Broadcasting...' : 'Broadcast Code Red Alert'),
          ),
          const SizedBox(height: 16),
          Text('Fire Equipment (${_equipment.length})', style: const TextStyle(fontWeight: FontWeight.w700)),
          const SizedBox(height: 6),
          if (_equipment.isEmpty)
            const Text('No equipment registered yet.', style: TextStyle(fontSize: 12.5))
          else
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final eq in _equipment.take(8))
                  Chip(
                    avatar: Icon(
                      eq['status'] == 'OK' ? Icons.check_circle : Icons.error_outline,
                      size: 16,
                      color: eq['status'] == 'OK' ? Colors.green.shade700 : AppTheme.danger,
                    ),
                    label: Text('${eq['asset_tag']} · ${eq['status']}', style: const TextStyle(fontSize: 11.5)),
                  ),
              ],
            ),
          const SizedBox(height: 14),
          const Card(
            child: Padding(
              padding: EdgeInsets.all(12),
              child: Text(
                'R.A.C.E.: Rescue patients · Alarm (Code Red / 101) · Confine doors/MGPS · Extinguish (P.A.S.S.) / Evacuate via stairs to Gate B.\nEmergency: Fire 101 · Ambulance 108',
                style: TextStyle(fontSize: 12, height: 1.45),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
