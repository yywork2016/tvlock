plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

android {
    namespace = "com.kidslock.tv"
    compileSdk = 34

    // 服务端地址可在构建时注入：./gradlew assembleDebug -PkidslockServerUrl=http://192.168.1.10:8080
    // 未注入时默认指向正式服务器：电视未绑定就不进入答题（S0），
    // 所以出厂必须有一个可连的地址，否则家长扫码也绑不上。
    val defaultServerUrl = (project.findProperty("kidslockServerUrl") as? String)
        ?.takeIf { it.isNotBlank() }
        ?: "http://127.0.0.1:8080"

    defaultConfig {
        applicationId = "com.kidslock.tv"
        minSdk = 24
        targetSdk = 34
        // 0.3.6：观看期不再挂倒计时悬浮窗——小米清理器看到「后台持有 system window」
        //        会 force-stop 整个包（112ms 内），包 stopped 后观看期结束无人拉起答题页。
        //        剩余时间改由前台服务通知显示。
        // 0.3.5：遥控器方向键手感——按下即响应、去掉选项的补间动画（一次按键从 4 帧降到 1 帧）。
        // 0.3.4：答题解锁时段——时段外静默（不锁屏/不拦应用/无挂件），时段内照常要求答题。
        // 0.3.3：开关机被拉起来后不再清零观看时段（DeviceLink 重连/档案同步不再重开一轮）。
        // 0.3.2：待机唤醒兜底——屏幕态轮询自愈，修复反复开关电视后界面不再出现。
        versionCode = 18
        versionName = "0.3.6"
        buildConfigField("String", "SERVER_BASE_URL", "\"$defaultServerUrl\"")
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    packaging {
        resources.excludes += "/META-INF/{AL2.0,LGPL2.1}"
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.activity:activity-compose:1.9.2")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.6")

    implementation(platform("androidx.compose:compose-bom:2024.09.02"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.foundation:foundation")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.runtime:runtime")

    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")

    // REST + WebSocket（服务端在局域网，TV 主动连）
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    // 配对二维码：只取 core 做矩阵编码，位图由本应用自己绘制，避免引入完整扫描库
    implementation("com.google.zxing:core:3.5.3")

    debugImplementation("androidx.compose.ui:ui-tooling")
}
