// Upstream SVGAPlayer-Android 2.6.1 sources; provenance in UPSTREAM.json.
// Recompile the unchanged Java protos against Wire 6.4.5 so enum adapter
// calls use the current JVM return descriptor rather than Wire 2.x's ABI.
plugins {
    id("com.android.library")
}

android {
    namespace = "com.opensource.svgaplayer"
    compileSdk = 37

    defaultConfig {
        minSdk = 24
        consumerProguardFiles("consumer-rules.pro")
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    // The generated public proto API extends Wire Message and exposes adapters.
    // Okio is supplied transitively by Wire; platform/Kotlin need no extra UI libs.
    api("com.squareup.wire:wire-runtime:6.4.5")
}
