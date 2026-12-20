plugins {
    id("com.android.application")
    id("kotlin-android")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

val launcherBuild =
    System.getenv("NEOAGENT_ANDROID_LAUNCHER_MODE")
        ?.trim()
        ?.lowercase() in setOf("1", "true", "yes", "on")
val applicationIdValue =
    if (launcherBuild) "com.neoagent.flutter_app.launcher" else "com.neoagent.flutter_app"
val applicationLabelValue = if (launcherBuild) "NeoAgent Launcher" else "NeoAgent"
val androidAppModeValue = if (launcherBuild) "launcher" else "standard"
val launcherHomeEnabledValue = launcherBuild.toString()

// The lite build ships without phone control: no accessibility service in the
// manifest, so Play Protect lets it install from outside a store. Everything
// else is the same app with the same id, so either build updates the other.
val phoneControlBuild =
    System.getenv("NEOAGENT_ANDROID_PHONE_CONTROL")
        ?.trim()
        ?.lowercase() !in setOf("0", "false", "no", "off")

android {
    namespace = "com.neoagent.flutter_app"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        isCoreLibraryDesugaringEnabled = true
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        applicationId = applicationIdValue
        minSdk = 26
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName
        manifestPlaceholders["neoagentAppLabel"] = applicationLabelValue
        manifestPlaceholders["neoagentAppMode"] = androidAppModeValue
        manifestPlaceholders["neoagentLauncherHomeEnabled"] =
            launcherHomeEnabledValue
    }

    // This key is public. It gives every build the same signature, so builds
    // install over each other; releases are then signed with the private key by
    // .github/actions/sign-android-release.
    signingConfigs {
        create("release") {
            storeFile = file("${rootProject.projectDir}/ci-release.keystore")
            storePassword = "neoagent-ci"
            keyAlias = "neoagent-ci"
            keyPassword = "neoagent-ci"
        }
    }

    buildTypes {
        release {
            signingConfig = signingConfigs.getByName("release")
        }
    }
}

dependencies {
    coreLibraryDesugaring("com.android.tools:desugar_jdk_libs:2.0.3")
    implementation("androidx.activity:activity-ktx:1.10.1")
    implementation("androidx.health.connect:connect-client:1.1.0")
    implementation("androidx.security:security-crypto:1.1.0")
    implementation("androidx.work:work-runtime-ktx:2.10.1")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}

androidComponents {
    onVariants { variant ->
        if (phoneControlBuild) {
            variant.sources.manifests.addStaticManifestFile("src/phoneControl/AndroidManifest.xml")
        }
    }
}

