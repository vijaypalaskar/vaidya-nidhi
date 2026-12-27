import 'package:razorpay_flutter/razorpay_flutter.dart';

/// Thin wrapper for Razorpay Route mobile checkout in Consumer / Doctor flavors.
class PaymentService {
  PaymentService({
    required void Function(PaymentSuccessResponse) onSuccess,
    required void Function(PaymentFailureResponse) onError,
  }) {
    _razorpay.on(Razorpay.EVENT_PAYMENT_SUCCESS, onSuccess);
    _razorpay.on(Razorpay.EVENT_PAYMENT_ERROR, onError);
  }

  final Razorpay _razorpay = Razorpay();

  void openCheckout({
    required String keyId,
    required String orderId,
    required int amountPaise,
    required String hospitalName,
    String description = 'Hospital Bill Payment',
  }) {
    _razorpay.open({
      'key': keyId,
      'order_id': orderId,
      'amount': amountPaise,
      'currency': 'INR',
      'name': hospitalName,
      'description': description,
      'theme': {'color': '#0F766E'},
    });
  }

  void dispose() => _razorpay.clear();
}
