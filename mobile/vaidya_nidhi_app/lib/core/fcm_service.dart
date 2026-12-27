import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'api_client.dart';

/// Safe FCM + local notification initializer.
/// Gracefully skips Firebase setup during widget tests or when google-services.json is absent.
class FcmService {
  static final FlutterLocalNotificationsPlugin _local = FlutterLocalNotificationsPlugin();
  static bool _initialized = false;

  static Future<void> initAndRegister({
    required ApiClient api,
    required String token,
    required String appFlavor,
  }) async {
    if (_initialized) return;
    try {
      await Firebase.initializeApp();
      const androidInit = AndroidInitializationSettings('@mipmap/ic_launcher');
      await _local.initialize(const InitializationSettings(android: androidInit));
      await FirebaseMessaging.instance.requestPermission();

      FirebaseMessaging.onMessage.listen((msg) async {
        final notif = msg.notification;
        if (notif == null) return;
        const details = NotificationDetails(
          android: AndroidNotificationDetails(
            'vaidya_nidhi_alerts',
            'Vaidya Nidhi Alerts',
            importance: Importance.high,
            priority: Priority.high,
          ),
        );
        await _local.show(
          msg.hashCode,
          notif.title ?? 'Vaidya Nidhi',
          notif.body ?? '',
          details,
        );
      });

      final fcmToken = await FirebaseMessaging.instance.getToken();
      if (fcmToken != null && fcmToken.isNotEmpty) {
        await api.post(
          '/api/mobile/devices',
          {'fcm_token': fcmToken, 'platform': defaultTargetPlatform.name, 'app_flavor': appFlavor},
          token: token,
        );
      }
      _initialized = true;
    } catch (_) {
      // Non-fatal in desktop/test/emulator runs without Play Services.
    }
  }
}
