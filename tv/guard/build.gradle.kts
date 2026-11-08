plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.kidslock.guard"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.kidslock.guard"
        minSdk = 24
        // 刻意低于 26（Android 8.0）：这是唯一能「静态注册屏幕唤醒广播」的办法。
        // targetSdk >= 26 的应用无法通过 AndroidManifest 收到 SCREEN_ON /
        // USER_PRESENT 这类隐式广播，而电视待机唤醒时系统只发这些广播
        // （2026-11-08 实证：唤醒仅 am_proc_start 了 smartpanel 的 BootReceiver）。
        // 同时顺带免除 SCHEDULE_EXACT_ALARM 与后台 FGS 限制。
        targetSdk = 25
        versionCode = 4
        versionName = "1.2.0"
    }

    buildTypes {
        release {
            isMinifyEnabled = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }
}

dependencies {
}
