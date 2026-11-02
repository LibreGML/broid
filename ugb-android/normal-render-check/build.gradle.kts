// Developer-only physical-device check APK. No launcher or production dependency.
plugins { id("com.android.application") }

android {
    namespace = "ge.mo.lin.rendercheck"
    compileSdk = 37
    defaultConfig {
        applicationId = "ge.mo.lin.rendercheck"
        minSdk = 24
        targetSdk = 37
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    // The installed target supplies these kept public APIs. Never package a
    // second SVGA/Wire implementation that could conceal target incompatibility.
    compileOnly(project(":svga-player"))
}
