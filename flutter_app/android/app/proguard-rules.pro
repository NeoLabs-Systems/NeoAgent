# R8 in AGP 9 drops the no-argument constructor Room reaches by reflection, so
# WorkManager's database could not be created and the app crashed on start.
-keep class * extends androidx.room.RoomDatabase { <init>(); }

# mobile_scanner 7.2.0 only keeps the top ML Kit package, so R8 strips the
# registrars ML Kit creates by reflection and the camera fails to start.
-keep class com.google.mlkit.** { *; }
-keep class com.google.android.gms.internal.mlkit_vision_barcode.** { *; }
