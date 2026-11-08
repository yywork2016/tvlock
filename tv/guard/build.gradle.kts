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
        // 刻意低于 31：免除 SCHEDULE_EXACT_ALARM 与后台 FGS 限制，
        // 老旧电视 ROM 兼容性最好；本包无 UI、无网络、无存储。
        targetSdk = 28
        versionCode = 1
        versionName = "1.0.0"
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
