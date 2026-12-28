import 'package:flutter/material.dart';
import 'api_client.dart';
import 'app_theme.dart';

/// Reusable Staff Self-Service ("My Space") tab synced live with /api/hr/me/*.
/// Works across Doctor Companion and Hospital Field Ops apps.
class MySpaceTab extends StatefulWidget {
  const MySpaceTab({super.key, required this.session, required this.api});

  final Session session;
  final ApiClient api;

  @override
  State<MySpaceTab> createState() => _MySpaceTabState();
}

class _MySpaceTabState extends State<MySpaceTab> {
  int _section = 0; // 0: Attendance, 1: Salary Slips, 2: Leaves
  bool _loading = false;
  List<dynamic> _attendance = [];
  List<dynamic> _slips = [];
  List<dynamic> _leaves = [];
  Map<String, dynamic>? _plan;
  Map<String, dynamic>? _onboarding;
  List<dynamic> _catalog = [];

  String get _currentMonth {
    final now = DateTime.now();
    return '${now.year}-${now.month.toString().padLeft(2, '0')}';
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final results = await Future.wait([
        widget.api.get('/api/hr/me/attendance?month=$_currentMonth', token: widget.session.token).catchError((_) => []),
        widget.api.get('/api/hr/me/slips', token: widget.session.token).catchError((_) => []),
        widget.api.get('/api/hr/me/leaves', token: widget.session.token).catchError((_) => []),
        widget.api.get('/api/plans/my-usage', token: widget.session.token).catchError((_) => null),
        widget.api.get('/api/onboarding/guide', token: widget.session.token).catchError((_) => null),
        widget.api.get('/api/plans/catalog', token: widget.session.token).catchError((_) => []),
      ]);
      if (mounted) {
        setState(() {
          _attendance = results[0] is List ? results[0] as List<dynamic> : [];
          _slips = results[1] is List ? results[1] as List<dynamic> : [];
          _leaves = results[2] is List ? results[2] as List<dynamic> : [];
          _plan = results[3] is Map ? Map<String, dynamic>.from(results[3] as Map) : null;
          _onboarding = results[4] is Map ? Map<String, dynamic>.from(results[4] as Map) : null;
          _catalog = results[5] is List ? results[5] as List<dynamic> : [];
        });
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _applyLeave() async {
    String leaveType = 'Casual';
    final today = DateTime.now().toIso8601String().substring(0, 10);
    final fromCtrl = TextEditingController(text: today);
    final toCtrl = TextEditingController(text: today);
    final reasonCtrl = TextEditingController();

    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDlg) => AlertDialog(
          title: const Text('Apply for Leave'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: leaveType,
                  decoration: const InputDecoration(labelText: 'Leave Type'),
                  items: const [
                    DropdownMenuItem(value: 'Casual', child: Text('Casual')),
                    DropdownMenuItem(value: 'Sick', child: Text('Sick')),
                    DropdownMenuItem(value: 'Earned', child: Text('Earned')),
                    DropdownMenuItem(value: 'Unpaid', child: Text('Unpaid')),
                  ],
                  onChanged: (v) => setDlg(() => leaveType = v ?? 'Casual'),
                ),
                const SizedBox(height: 10),
                TextField(controller: fromCtrl, decoration: const InputDecoration(labelText: 'From (YYYY-MM-DD)')),
                const SizedBox(height: 10),
                TextField(controller: toCtrl, decoration: const InputDecoration(labelText: 'To (YYYY-MM-DD)')),
                const SizedBox(height: 10),
                TextField(controller: reasonCtrl, maxLines: 2, decoration: const InputDecoration(labelText: 'Reason')),
              ],
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
            FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Submit')),
          ],
        ),
      ),
    );

    if (ok == true && reasonCtrl.text.trim().isNotEmpty) {
      try {
        await widget.api.post(
          '/api/ops/leaves',
          {
            'leave_type': leaveType,
            'from_date': fromCtrl.text.trim(),
            'to_date': toCtrl.text.trim(),
            'reason': reasonCtrl.text.trim(),
            'employee_name': widget.session.fullName,
          },
          token: widget.session.token,
        );
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Leave request submitted to HR')));
        }
        _load();
      } catch (_) {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Could not submit leave request')));
        }
      }
    }
    fromCtrl.dispose();
    toCtrl.dispose();
    reasonCtrl.dispose();
  }

  void _showPlansCatalogSheet() {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (ctx) => DraggableScrollableSheet(
        expand: false,
        initialChildSize: 0.72,
        maxChildSize: 0.92,
        builder: (_, ctrl) => ListView(
          controller: ctrl,
          padding: const EdgeInsets.all(18),
          children: [
            Row(
              children: [
                const Icon(Icons.workspace_premium_outlined, color: AppTheme.teal),
                const SizedBox(width: 8),
                const Expanded(
                  child: Text('Plan Catalog & Licensing Models', style: TextStyle(fontSize: 16.5, fontWeight: FontWeight.w800)),
                ),
                IconButton(onPressed: () => Navigator.pop(ctx), icon: const Icon(Icons.close)),
              ],
            ),
            const SizedBox(height: 6),
            if (_catalog.isEmpty)
              const Padding(padding: EdgeInsets.all(12), child: Text('Plan catalog is currently unavailable.')),
            for (final p in _catalog)
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Flexible(child: Text('${p['display_name'] ?? p['plan_key']}', style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 14))),
                          Text('₹${p['monthly_inr'] ?? 0}/mo', style: const TextStyle(fontWeight: FontWeight.w800, color: AppTheme.teal)),
                        ],
                      ),
                      if ((p['tagline']?.toString() ?? '').isNotEmpty)
                        Text(p['tagline'].toString(), style: const TextStyle(fontSize: 11.5)),
                      const SizedBox(height: 6),
                      Text(
                        'One-Time: ₹${p['one_time_inr'] ?? 0}  ·  AMC: ₹${p['amc_annual_inr'] ?? 0}/yr\n'
                        'Lease: ₹${p['lease_monthly_inr'] ?? 0}/mo  ·  Deposit: ₹${p['lease_deposit_inr'] ?? 0}',
                        style: const TextStyle(fontSize: 11.5, height: 1.4),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final presentDays = _attendance.where((a) => a['status'] == 'Present').length;
    final latestNet = _slips.isNotEmpty ? _slips.first['net_inr'] ?? 0 : 0;
    final planName = _plan?['plan_name']?.toString() ?? '';
    final licType = _plan?['license_type']?.toString() ?? 'Subscription';
    final licLabel = licType == 'OneTime'
        ? 'One-Time + AMC'
        : licType == 'Lease'
            ? 'Lease / Rent'
            : 'SaaS';
    final pillText = planName.isNotEmpty ? '$planName · $licLabel' : licLabel;
    final licDetail = licType == 'OneTime'
        ? 'Fee ₹${_plan?['one_time_fee_inr'] ?? 0} · AMC ₹${_plan?['amc_annual_inr'] ?? 0}/yr${(_plan?['amc_valid_until']?.toString() ?? '').isNotEmpty ? ' · till ${_plan?['amc_valid_until']}' : ''}'
        : licType == 'Lease'
            ? 'Lease ₹${_plan?['lease_monthly_inr'] ?? 0}/mo · Dep ₹${_plan?['lease_deposit_inr'] ?? 0}'
            : 'SaaS ₹${_plan?['mrr_inr'] ?? 0}/mo';
    final onbPct = ((_onboarding?['percent'] as num?) ?? 0).toInt();

    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_plan != null || _onboarding != null)
            Card(
              margin: const EdgeInsets.only(bottom: 12),
              child: InkWell(
                borderRadius: BorderRadius.circular(12),
                onTap: _catalog.isNotEmpty ? _showPlansCatalogSheet : null,
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Flexible(
                            child: Text(
                              widget.session.tenantName,
                              style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 13.5),
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          Chip(
                            visualDensity: VisualDensity.compact,
                            label: Text(pillText, style: const TextStyle(fontSize: 10.5, fontWeight: FontWeight.w700)),
                          ),
                        ],
                      ),
                      if (_plan != null)
                        Text(licDetail, style: const TextStyle(fontSize: 11.5)),
                      if (_onboarding != null) ...[
                        const SizedBox(height: 8),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          children: [
                            Text(
                              'Onboarding: ${_onboarding!['completed_count']}/${_onboarding!['total_count']} steps',
                              style: const TextStyle(fontSize: 11.5),
                            ),
                            Text('$onbPct% Ready', style: const TextStyle(fontSize: 11.5, fontWeight: FontWeight.w700, color: AppTheme.teal)),
                          ],
                        ),
                        const SizedBox(height: 4),
                        LinearProgressIndicator(value: onbPct / 100.0, minHeight: 5),
                      ],
                    ],
                  ),
                ),
              ),
            ),
          SegmentedButton<int>(
            showSelectedIcon: false,
            segments: const [
              ButtonSegment(value: 0, label: Text('Attendance'), icon: Icon(Icons.event_available, size: 16)),
              ButtonSegment(value: 1, label: Text('Slips'), icon: Icon(Icons.payments_outlined, size: 16)),
              ButtonSegment(value: 2, label: Text('Leaves'), icon: Icon(Icons.beach_access_outlined, size: 16)),
            ],
            selected: {_section},
            onSelectionChanged: (s) => setState(() => _section = s.first),
          ),
          const SizedBox(height: 12),
          if (_loading) const LinearProgressIndicator(minHeight: 2),
          const SizedBox(height: 8),
          if (_section == 0) ...[
            Card(
              child: ListTile(
                leading: const Icon(Icons.fact_check_outlined, color: AppTheme.teal),
                title: Text('$presentDays Present Days ($_currentMonth)'),
                subtitle: Text('${_attendance.length} total attendance entries synced'),
              ),
            ),
            if (_attendance.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('No attendance entries recorded for this month yet.'),
                ),
              ),
            for (final a in _attendance)
              Card(
                child: ListTile(
                  title: Text('${a['date'] ?? ''} · ${a['shift_name'] ?? 'Shift'}'),
                  subtitle: Text('In: ${a['check_in_time'] ?? '—'}  Out: ${a['check_out_time'] ?? '—'}  OT: ${a['overtime_hours'] ?? 0}h'),
                  trailing: Text(
                    a['status']?.toString() ?? '',
                    style: TextStyle(
                      fontWeight: FontWeight.w700,
                      color: a['status'] == 'Present' ? Colors.green.shade700 : AppTheme.teal,
                    ),
                  ),
                ),
              ),
          ],
          if (_section == 1) ...[
            Card(
              child: ListTile(
                leading: const Icon(Icons.account_balance_wallet_outlined, color: AppTheme.teal),
                title: Text('Latest Net Salary: ₹$latestNet'),
                subtitle: Text('${_slips.length} monthly slip(s) archived'),
              ),
            ),
            if (_slips.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('No salary slips generated yet for your account.'),
                ),
              ),
            for (final s in _slips)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.receipt_long_outlined, color: AppTheme.teal),
                  title: Text('${s['payroll_month'] ?? ''} · Net ₹${s['net_inr'] ?? 0}'),
                  subtitle: Text('Gross ₹${s['gross_inr'] ?? s['net_inr'] ?? 0} · Days: ${s['payable_days'] ?? s['days_worked'] ?? '—'}'),
                  trailing: Text(s['status']?.toString() ?? 'Paid', style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600)),
                ),
              ),
          ],
          if (_section == 2) ...[
            FilledButton.icon(
              onPressed: _applyLeave,
              icon: const Icon(Icons.add_circle_outline),
              label: const Text('Apply for Leave'),
            ),
            const SizedBox(height: 12),
            if (_leaves.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('No leave requests submitted yet.'),
                ),
              ),
            for (final l in _leaves)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.date_range_outlined, color: AppTheme.teal),
                  title: Text('${l['leave_type'] ?? 'Leave'} (${l['from_date'] ?? ''} → ${l['to_date'] ?? ''})'),
                  subtitle: Text(l['reason']?.toString() ?? ''),
                  trailing: Text(l['status']?.toString() ?? 'Pending', style: const TextStyle(fontWeight: FontWeight.w700)),
                ),
              ),
          ],
        ],
      ),
    );
  }
}
