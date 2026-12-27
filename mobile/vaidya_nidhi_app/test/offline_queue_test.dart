import 'package:flutter_test/flutter_test.dart';
import 'package:vaidya_nidhi_app/core/offline_queue.dart';

void main() {
  test('QueuedFieldAction JSON round-trip', () {
    const action = QueuedFieldAction(
      id: '101',
      category: 'BedCleaned',
      location: 'ICU-2',
      notes: 'Ready',
      queuedAt: '2026-12-27T17:00:00Z',
    );
    final decoded = QueuedFieldAction.fromJson(action.toJson());
    expect(decoded.id, '101');
    expect(decoded.category, 'BedCleaned');
    expect(decoded.location, 'ICU-2');
  });
}
