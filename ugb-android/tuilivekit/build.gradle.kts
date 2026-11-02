// Vendored from the read-only TUIKit_Android/live/tuilivekit reference (its
// upstream pins rtc_room_engine/atomicx-core 4.3.0.25 match the app catalog).
// Migrated to the AGP 9 built-in Kotlin plugin; LiteAVSDK (TRTC) resolves
// transitively from rtc_room_engine and is only re-declared if symbols miss.
plugins {
    id("com.android.library")
}

android {
    namespace = "com.trtc.uikit.livekit"
    compileSdk = 37

    defaultConfig {
        minSdk = 21
        buildConfigField("boolean", "LIVE_DEV_MODE", "false")
    }

    buildFeatures {
        buildConfig = true
    }

    lint {
        disable += "StringFormatInvalid"
        // Vendored upstream module: keep app-level lint strict while not
        // failing on upstream files (runtime guards live upstream).
        abortOnError = false
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    sourceSets {
        getByName("main") {
            res.srcDirs(
                "src/main/res",
                "src/main/res-common",
                "src/main/res-anchor-prepare",
                "src/main/res-anchor-boardcast",
                "src/main/res-audience-list",
                "src/main/res-audio-effect",
                "src/main/res-barrage",
                "src/main/res-beauty",
                "src/main/res-gift",
                "src/main/res-room-info",
                "src/main/res-livelist",
                "src/main/res-network-info",
                "src/main/res-karaoke",
            )
        }
    }
}

dependencies {
    api(project(":atomic_x"))
    api(libs.androidx.appcompat)
    api(libs.material)
    api(libs.androidx.constraintlayout)
    api("androidx.gridlayout:gridlayout:1.0.0")
    api("androidx.cardview:cardview:1.0.0")
    api(libs.gson)
    api(libs.flexbox)
    implementation(libs.glide.transformations)
    implementation(project(":svga-player"))
    implementation(libs.androidx.recyclerview)
    api(libs.tuicore)
    api(libs.tuikit.room.engine)
    api(libs.tuikit.atomicx.core)
    api(libs.tuikit.im)
}
