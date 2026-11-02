pluginManagement {
    repositories {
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
        google()
        mavenCentral()
        maven(url = "https://mirrors.tencent.com/nexus/repository/maven-public/")
        maven(url = "https://mirrors.tencent.com/repository/maven/liteavsdk")
    }
}

rootProject.name = "ugb-android"
include(":app")
include(":atomic_x")
include(":tuilivekit")
include(":tuicallkit")
include(":svga-player")
include(":normal-render-check")
