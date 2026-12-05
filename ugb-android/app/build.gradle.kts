import java.util.Properties
import java.util.Base64
import java.security.MessageDigest

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.serialization)
}

// One public source drives both platform/WebView NSC and OkHttp pins.
val tlsConfigText = providers.fileContents(layout.projectDirectory.file("security/tls-pins.properties")).asText.get()
val tlsConfig = Properties().apply { load(tlsConfigText.reader()) }
fun tlsBoolean(name: String): Boolean = when (tlsConfig.getProperty(name)?.trim()) {
    "true" -> true
    "false" -> false
    else -> error("TLS $name must be explicitly true or false")
}
val tlsEnforce = tlsBoolean("enforce")
val tlsRotationValidated = tlsBoolean("rotationValidated")
val tlsActive = tlsConfig.getProperty("active", "").trim()
val tlsBackup = tlsConfig.getProperty("backup", "").trim()
fun validTlsDigest(value: String): Boolean = runCatching {
    val bytes = Base64.getDecoder().decode(value)
    bytes.size == 32 && Base64.getEncoder().encodeToString(bytes) == value
}.getOrDefault(false)
require((tlsActive.isEmpty() || validTlsDigest(tlsActive)) && (tlsBackup.isEmpty() || validTlsDigest(tlsBackup))) {
    "TLS pins must be canonical Base64 SHA-256 SPKI digests"
}
require(!tlsEnforce || (validTlsDigest(tlsActive) && validTlsDigest(tlsBackup) && tlsActive != tlsBackup && tlsRotationValidated)) {
    "TLS pin enforcement requires two distinct valid SPKI keys and explicit rotationValidated=true"
}

abstract class GenerateTlsResources : DefaultTask() {
    @get:Input abstract val enforce: Property<Boolean>
    @get:Input abstract val active: Property<String>
    @get:Input abstract val backup: Property<String>
    @get:OutputDirectory abstract val outputDirectory: DirectoryProperty

    @TaskAction fun generate() {
        val pinDomain = if (enforce.get()) """
            <domain-config cleartextTrafficPermitted="false">
                <domain includeSubdomains="false">minip.jsxzygb.com</domain>
                <pin-set>
                    <pin digest="SHA-256">${active.get()}</pin>
                    <pin digest="SHA-256">${backup.get()}</pin>
                </pin-set>
            </domain-config>
        """.trimIndent() else ""
        val xml = """
            <?xml version="1.0" encoding="utf-8"?>
            <network-security-config>
                <base-config cleartextTrafficPermitted="false">
                    <trust-anchors><certificates src="system" /></trust-anchors>
                </base-config>
        """.trimIndent() + "\n" + pinDomain + "\n" + """
                <debug-overrides>
                    <trust-anchors><certificates src="user" overridePins="true" /></trust-anchors>
                </debug-overrides>
            </network-security-config>
        """.trimIndent()
        outputDirectory.file("xml/network_security_config.xml").get().asFile.apply {
            parentFile.mkdirs()
            writeText(xml)
        }
    }
}
val generateTlsResources = tasks.register<GenerateTlsResources>("generateTlsResources") {
    enforce.set(tlsEnforce)
    active.set(tlsActive)
    backup.set(tlsBackup)
    outputDirectory.set(layout.buildDirectory.dir("generated/res/tlsPolicy"))
}

/** Verify the shipped bytes on every build; do not require Node on build hosts. */
abstract class VerifyPackagedH5 : DefaultTask() {
    @get:InputDirectory abstract val htmlDirectory: DirectoryProperty
    @get:InputFile abstract val policySource: RegularFileProperty

    @TaskAction fun verify() {
        val basePolicy = Regex("private val csp = \"([^\"]+)\"")
            .find(policySource.get().asFile.readText())?.groupValues?.get(1)
            ?: error("Missing shared H5 CSP policy")
        fun directives(value: String): Map<String, String> {
            val parts = value.split(';').map { it.trim() }.filter { it.isNotEmpty() }
            val parsed = parts.map { it.substringBefore(' ') to it.substringAfter(' ', "").trim() }
            require(parsed.map { it.first }.distinct().size == parsed.size) { "Duplicate H5 CSP directive" }
            return parsed.toMap()
        }
        val baseDirectives = directives(basePolicy)
        val scriptPattern = Regex("<script\\b([^>]*)>([\\s\\S]*?)</script\\s*>", RegexOption.IGNORE_CASE)
        val metaPattern = Regex("<meta\\s+http-equiv=\"Content-Security-Policy\"\\s+content=\"([^\"]+)\"\\s*/?>", RegexOption.IGNORE_CASE)
        val anyCspMeta = Regex("<meta\\b[^>]*http-equiv\\s*=\\s*['\"]Content-Security-Policy['\"]", RegexOption.IGNORE_CASE)
        val pages = htmlDirectory.get().asFile.listFiles().orEmpty().filter { it.extension == "html" }
        require(pages.isNotEmpty()) { "No packaged H5 pages" }
        pages.forEach { page ->
            // HTML parsers normalize newlines before CSP script hashing.
            val html = page.readText().replace("\r\n", "\n").replace("\r", "\n")
            val head = Regex("<head\\b[^>]*>([\\s\\S]*?)</head>", RegexOption.IGNORE_CASE)
                .find(html)?.groupValues?.get(1)?.trimStart().orEmpty()
            val meta = metaPattern.find(head)
            require(meta != null && meta.range.first == 0 && anyCspMeta.findAll(html).count() == 1) {
                "${page.name}: CSP must be the unique first head element"
            }
            require(!Regex("[\\s/<]on[a-z][\\w:-]*\\s*=", RegexOption.IGNORE_CASE).containsMatchIn(html)) {
                "${page.name}: inline event attributes are prohibited"
            }
            require(!Regex("javascript\\s*:", RegexOption.IGNORE_CASE).containsMatchIn(html)) {
                "${page.name}: javascript URLs are prohibited"
            }
            val hashes = scriptPattern.findAll(html).map { script ->
                require(!Regex("\\bsrc\\s*=", RegexOption.IGNORE_CASE).containsMatchIn(script.groupValues[1])) {
                    "${page.name}: external scripts are prohibited"
                }
                val digest = MessageDigest.getInstance("SHA-256").digest(script.groupValues[2].toByteArray(Charsets.UTF_8))
                "'sha256-${Base64.getEncoder().encodeToString(digest)}'"
            }.distinct().toList()
            val actual = directives(meta.groupValues[1])
            val expectedScripts = if (hashes.isEmpty()) "'none'" else hashes.joinToString(" ")
            require(actual == baseDirectives + ("script-src" to expectedScripts)) {
                "${page.name}: CSP script hashes or shared directives drifted; run .tools/sync-h5-csp.cjs"
            }
        }
        logger.lifecycle("Packaged H5 CSP: ${pages.size} pages verified")
    }
}
val verifyPackagedH5 = tasks.register<VerifyPackagedH5>("verifyPackagedH5") {
    htmlDirectory.set(layout.projectDirectory.dir("src/main/assets/h5"))
    policySource.set(layout.projectDirectory.file("src/main/java/ge/mo/lin/common/security/WebUrlPolicy.kt"))
}
tasks.named("preBuild").configure { dependsOn(verifyPackagedH5) }
androidComponents.onVariants { variant ->
    variant.sources.res?.addGeneratedSourceDirectory(generateTlsResources, GenerateTlsResources::outputDirectory)
}

/** 正式签名：`ugb-android/keystore.properties` + `app/ugb-release.jks`（永不进 Git；CD 从 Secrets 注入）。 */
val keystorePropertiesFile = rootProject.file("keystore.properties")
val keystoreProperties = Properties().apply {
    if (keystorePropertiesFile.exists()) {
        keystorePropertiesFile.inputStream().use { load(it) }
    }
}

// 各 buildType 的 API 基址：允许 -PugbApiBaseUrl / -PugbStagingApiBaseUrl
// 或环境变量覆盖。正式包默认仍指向生产；staging 构建类型默认指向同机
// staging 反代（127.0.0.1），CI/真机写操作只在 staging 跑（#41）。
val apiBaseUrl = (findProperty("ugbApiBaseUrl") as String?)?.trim().orEmpty()
    .ifEmpty { System.getenv("UGB_API_BASE_URL")?.trim().orEmpty() }
    .ifEmpty { "https://minip.jsxzygb.com/ugb-api" }
val stagingApiBaseUrl = (findProperty("ugbStagingApiBaseUrl") as String?)?.trim().orEmpty()
    .ifEmpty { System.getenv("UGB_STAGING_API_BASE_URL")?.trim().orEmpty() }
    .ifEmpty { "http://127.0.0.1:8081/ugb-api" }

android {
    namespace = "ge.mo.lin"
    compileSdk {
        version = release(37)
    }

    defaultConfig {
        applicationId = "ge.mo.lin"
        minSdk = 24
        targetSdk = 37
        versionCode = 4
        versionName = "1.0-20261115-1820"

        buildConfigField("boolean", "UGB_TLS_PIN_ENFORCE", tlsEnforce.toString())
        buildConfigField("boolean", "UGB_TLS_PIN_ROTATION_VALIDATED", tlsRotationValidated.toString())
        buildConfigField("String", "UGB_TLS_PIN_ACTIVE", "\"$tlsActive\"")
        buildConfigField("String", "UGB_TLS_PIN_BACKUP", "\"$tlsBackup\"")
        // 微信开放平台移动应用 AppID；当前沿用商户已绑定小程序 AppID，正式 APP 支付需换移动应用并完成包名签名绑定。
        buildConfigField("String", "WECHAT_APP_ID", "\"wx6b3f4f9680d78e03\"")

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        // Drop x86/x86_64 JNI from TIM/TRTC/MMKV — production devices are ARM.
        ndk {
            abiFilters += listOf("armeabi-v7a", "arm64-v8a")
        }
    }

    packaging {
        jniLibs {
            // Avoid storing uncompressed duplicates of filtered ABIs.
            useLegacyPackaging = false
        }
    }
    buildFeatures {
        viewBinding = true
        buildConfig = true
    }

    signingConfigs {
        if (keystorePropertiesFile.exists()) {
            create("release") {
                val storeRel = keystoreProperties.getProperty("storeFile")?.trim().orEmpty()
                require(storeRel.isNotEmpty()) { "keystore.properties missing storeFile" }
                storeFile = rootProject.file(storeRel)
                storePassword = keystoreProperties.getProperty("storePassword")
                keyAlias = keystoreProperties.getProperty("keyAlias")
                keyPassword = keystoreProperties.getProperty("keyPassword")
                require(storeFile?.exists() == true) { "Release keystore missing: ${storeFile?.absolutePath}" }
            }
        }
    }

    buildTypes {
        debug {
            buildConfigField("String", "UGB_API_BASE_URL", "\"$apiBaseUrl\"")
        }
        // staging：只给真机写操作/联调用，默认不指向生产，安装包与正式包共存。
        create("staging") {
            initWith(getByName("debug"))
            applicationIdSuffix = ".staging"
            buildConfigField("String", "UGB_API_BASE_URL", "\"$stagingApiBaseUrl\"")
            signingConfig = signingConfigs.getByName("debug")
            // 依赖的库模块只有 debug/release：staging 必须回退到 debug 变体，
            // 否则 assembleStaging 在变体匹配阶段就失败（#41 每夜 staging 回归）。
            matchingFallbacks += listOf("debug")
        }
        release {
            // Preserve source image bytes; PNG re-compression is independent
            // from R8 and stalls the native compiler on legacy artwork.
            buildConfigField("String", "UGB_API_BASE_URL", "\"$apiBaseUrl\"")
            isCrunchPngs = false
            optimization {
                enable = true
            }
            // CI (no Secrets file) configures with debug signing; CD injects keystore for assembleRelease.
            signingConfig = if (keystorePropertiesFile.exists()) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
        }
        create("releaseValidation") {
            initWith(getByName("release"))
            // Same optimizer and non-debuggable behavior; only the local signing
            // identity differs so the existing physical install/data are retained.
            buildConfigField("String", "UGB_API_BASE_URL", "\"$apiBaseUrl\"")
            isDebuggable = false
            signingConfig = signingConfigs.getByName("debug")
            matchingFallbacks += listOf("release")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_21
        targetCompatibility = JavaVersion.VERSION_21
    }
}

dependencies {
    implementation(libs.androidx.activity.ktx)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.constraintlayout)
    implementation(libs.flexbox)
    implementation(libs.androidx.recyclerview)
    implementation(libs.androidx.viewpager2)
    implementation(libs.androidx.swiperefreshlayout)
    implementation(libs.retrofit)
    implementation(libs.retrofit.kotlinx.serialization)
    implementation(libs.okhttp)
    implementation(libs.okhttp.logging)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.process)
    implementation(libs.coil)
    implementation("androidx.media3:media3-exoplayer:1.11.1")
    implementation("androidx.media3:media3-ui:1.11.1")
    implementation("androidx.media3:media3-datasource-okhttp:1.11.1")
    implementation(libs.mmkv)
    implementation(libs.wechat.sdk)
    // libpag removed: no app call sites; room pop UI uses drawables/SVGA.
    implementation(project(":svga-player"))
    implementation(libs.lottie)
    implementation(libs.zxing.core)
    implementation(libs.androidx.biometric)
    implementation(libs.tuikit.atomicx.core)
    implementation(libs.tuikit.room.engine)
    implementation(libs.tuikit.im)
    // The precompiled SDK retains Parcelize as a binary-only annotation.
    compileOnly("org.jetbrains.kotlin:kotlin-parcelize-runtime:2.4.20")
    implementation(project(":tuilivekit"))
    implementation(project(":tuicallkit"))
    implementation(libs.androidx.core.ktx)
    implementation(libs.material)
    testImplementation(libs.junit)
    testImplementation(libs.okhttp.mockwebserver)
    testImplementation(libs.okhttp.tls)
    androidTestImplementation(libs.androidx.espresso.core)
    androidTestImplementation(libs.androidx.junit)
    androidTestImplementation("androidx.test.uiautomator:uiautomator:2.3.0")
}
