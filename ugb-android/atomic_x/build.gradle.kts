// Vendored from the read-only TUIKit_Android/atomic_x reference (upstream pins
// match io.trtc.uikit:atomicx-core/rtc_room_engine 4.3.0.25). Migrated to the
// AGP 9 built-in Kotlin plugin: no kotlin-android plugin and no kotlinOptions.
plugins {
    id("com.android.library")
}

android {
    namespace = "io.trtc.tuikit.atomicx"
    compileSdk = 37

    defaultConfig {
        minSdk = 21
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    // Vendored upstream code carries runtime guards for its own NewApi/FGS
    // usage; keep app-level lint strict while not failing on upstream files.
    lint {
        abortOnError = false
    }
}

dependencies {
    api(libs.material)
    api(libs.gson)
    api(libs.androidx.core.ktx)
    api(libs.kotlinx.coroutines.android)
    api(libs.glide)
    api(libs.tuikit.room.engine)
    api(libs.tuikit.atomicx.core)
    api(libs.tuicore)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.constraintlayout)
    implementation(libs.androidx.recyclerview)
}
