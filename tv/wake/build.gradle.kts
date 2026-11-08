plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.kidslock.wake"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.kidslock.wake"
        minSdk = 24
        // 与守护包同理：targetSdk < 26 才能静态接收 SCREEN_ON 这类隐式广播。
        // 本包不含任何 Service/Alarm，待机期间进程数恒为 0。
        targetSdk = 25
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
