import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:vaidya_nidhi_app/core/app_theme.dart';
import 'package:vaidya_nidhi_app/main_consumer.dart';
import 'package:vaidya_nidhi_app/main_doctor.dart';
import 'package:vaidya_nidhi_app/main_field_ops.dart';

void main() {
  testWidgets('ConsumerPlatformApp renders patient login screen', (tester) async {
    await tester.pumpWidget(const ConsumerPlatformApp());
    expect(find.text('Vaidya Nidhi — Patient'), findsWidgets);
    expect(find.text('patient.demo'), findsOneWidget);
    expect(find.text('Sign In'), findsOneWidget);
  });

  testWidgets('DoctorCompanionApp renders doctor login screen', (tester) async {
    await tester.pumpWidget(const DoctorCompanionApp());
    expect(find.text('Vaidya Nidhi — Doctor'), findsWidgets);
    expect(find.text('dr.deshmukh'), findsWidgets);
    expect(find.text('rmo.ewh'), findsOneWidget);
    expect(find.text('Sign In'), findsOneWidget);
  });

  testWidgets('FieldOpsApp renders role-adaptive field ops login screen', (tester) async {
    await tester.pumpWidget(const FieldOpsApp());
    expect(find.text('Vaidya Nidhi — Field Ops'), findsWidgets);
    expect(find.text('guard.ewh'), findsWidgets);
    expect(find.text('hk.ewh'), findsOneWidget);
    expect(find.text('Sign In'), findsOneWidget);
  });

  test('AppTheme toggles cleanly between light and dark mode', () {
    AppTheme.mode.value = ThemeMode.light;
    AppTheme.toggle();
    expect(AppTheme.mode.value, ThemeMode.dark);
    AppTheme.toggle();
    expect(AppTheme.mode.value, ThemeMode.light);
  });
}
