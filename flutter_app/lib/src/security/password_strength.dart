import 'package:neolabs_flutter/neolabs_flutter.dart';

const int minPasswordLength = neoMinPasswordLength;
const int minPasswordScore = neoMinPasswordScore;

typedef PasswordStrengthEvaluation = NeoPasswordStrength;

bool hasSequentialPattern(String password) => neoHasSequentialPattern(password);

PasswordStrengthEvaluation evaluatePasswordStrength({
  required String password,
  String username = '',
  String email = '',
}) => evaluateNeoPasswordStrength(
  password: password,
  username: username,
  email: email,
);
