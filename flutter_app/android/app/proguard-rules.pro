# R8 in AGP 9 drops the no-argument constructor Room reaches by reflection, so
# WorkManager's database could not be created and the app crashed on start.
-keep class * extends androidx.room.RoomDatabase { <init>(); }
