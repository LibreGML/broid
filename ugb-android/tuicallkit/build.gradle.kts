// Vendored from TUIKit_Android/call/tuicallkit-kt (TUICallKit Kotlin UI).
// AGP 9 built-in Kotlin; pins match ugb-android version catalog.
plugins {
    id("com.android.library")
}

android {
    namespace = "com.tencent.qcloud.tuikit.tuicallkit"
    compileSdk = 37

    defaultConfig {
        minSdk = 21
    }

    lint {
        disable += "StringFormatInvalid"
        abortOnError = false
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_21
        targetCompatibility = JavaVersion.VERSION_21
    }

    sourceSets {
        getByName("main") {
            res.srcDirs(
                "src/main/res",
                "src/main/res-callview",
            )
        }
    }
}

dependencies {
    api(project(":atomic_x"))
    api(libs.androidx.appcompat)
    api(libs.material)
    api(libs.androidx.constraintlayout)
    api(libs.androidx.recyclerview)
    api(libs.gson)
    api(libs.tuicore)
    api(libs.tuikit.im)
    api(libs.tuikit.room.engine)
    api(libs.tuikit.atomicx.core)
    api(libs.tuikit.common)
}
