import 'dart:convert';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class QueuedFieldAction {
  const QueuedFieldAction({
    required this.id,
    required this.category,
    required this.location,
    required this.notes,
    required this.queuedAt,
  });

  final String id;
  final String category;
  final String location;
  final String notes;
  final String queuedAt;

  Map<String, dynamic> toJson() => {
        'id': id,
        'category': category,
        'location': location,
        'notes': notes,
        'queued_at': queuedAt,
      };

  factory QueuedFieldAction.fromJson(Map<String, dynamic> j) => QueuedFieldAction(
        id: j['id']?.toString() ?? '',
        category: j['category']?.toString() ?? '',
        location: j['location']?.toString() ?? '',
        notes: j['notes']?.toString() ?? '',
        queuedAt: j['queued_at']?.toString() ?? '',
      );
}

/// Offline-first queue mirrored from kasliwal-poorva OfflineGuardQueue.
class OfflineOpsQueue {
  OfflineOpsQueue({FlutterSecureStorage? storage})
      : _storage = storage ?? const FlutterSecureStorage();

  static const _key = 'vn_field_ops_queue_v1';
  final FlutterSecureStorage _storage;

  Future<List<QueuedFieldAction>> list() async {
    final raw = await _storage.read(key: _key);
    if (raw == null || raw.isEmpty) return [];
    final items = jsonDecode(raw) as List<dynamic>;
    return items.map((e) => QueuedFieldAction.fromJson(Map<String, dynamic>.from(e as Map))).toList();
  }

  Future<void> enqueue(QueuedFieldAction action) async {
    final existing = await list();
    existing.add(action);
    await _storage.write(key: _key, value: jsonEncode(existing.map((e) => e.toJson()).toList()));
  }

  Future<void> clear() => _storage.delete(key: _key);
}
