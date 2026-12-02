import 'package:neolabs_flutter/neolabs_flutter.dart';

typedef WebAuthnException = NeoWebAuthnException;
typedef WebAuthnClient = NeoWebAuthnClient;

WebAuthnClient createWebAuthnClient() => createNeoWebAuthnClient();
