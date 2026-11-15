pluginManagement {
    repositories {
        // CN mirrors first for Gitea CI / LAN runners; fall back to official.
        maven(url = "https://maven.aliyun.com/repository/google")
        maven(url = "https://maven.aliyun.com/repository/public")
        maven(url = "https://maven.aliyun.com/repository/gradle-plugin")
        google {
            content {
                includeGroupByRegex("com\\.android.*")
                includeGroupByRegex("com\\.google.*")
                includeGroupByRegex("androidx.*")
            }
        }
        mavenCentral()
        gradlePluginPortal()
    }
}
plugins {
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        maven(url = "https://maven.aliyun.com/repository/google")
        maven(url = "https://maven.aliyun.com/repository/public")
        maven(url = "https://mirrors.tencent.com/nexus/repository/maven-public/")
        maven(url = "https://mirrors.tencent.com/repository/maven/liteavsdk")
        google()
        mavenCentral()
    }
}

rootProject.name = "ugb-android"
include(":app")
include(":atomic_x")
include(":tuilivekit")
include(":tuicallkit")
include(":svga-player")
include(":normal-render-check")
