import org.jetbrains.kotlin.gradle.dsl.JvmTarget

val defaultStoreFile = file("${System.getProperty("user.home")}/.android/smarthome-release.jks")
val releaseStoreFile = providers.environmentVariable("SMARTHOME_RELEASE_STORE_FILE").orNull
    ?: if (defaultStoreFile.exists()) defaultStoreFile.absolutePath else null
val releaseStorePassword = providers.environmentVariable("SMARTHOME_RELEASE_STORE_PASSWORD").orNull
    ?: if (defaultStoreFile.exists()) "smarthome-release" else null
val releaseKeyAlias = providers.environmentVariable("SMARTHOME_RELEASE_KEY_ALIAS").orNull
    ?: if (defaultStoreFile.exists()) "smarthome" else null
val releaseKeyPassword = providers.environmentVariable("SMARTHOME_RELEASE_KEY_PASSWORD").orNull
    ?: if (defaultStoreFile.exists()) "smarthome-release" else null
val hasReleaseSigning = listOf(
    releaseStoreFile,
    releaseStorePassword,
    releaseKeyAlias,
    releaseKeyPassword,
).all { !it.isNullOrBlank() }

plugins {
    id("com.android.application")
    kotlin("android")
}

android {
    namespace = "com.ubunatic.smarthome.app"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.ubunatic.smarthome.app"
        minSdk = 26
        targetSdk = 34
        versionCode = 2
        versionName = "0.1.1"
    }

    buildFeatures {
        viewBinding = true
        buildConfig = true
    }

    signingConfigs {
        getByName("debug") {
            enableV1Signing = true
            enableV2Signing = true
        }
        if (hasReleaseSigning) {
            create("release") {
                storeFile = file(requireNotNull(releaseStoreFile))
                storePassword = requireNotNull(releaseStorePassword)
                keyAlias = requireNotNull(releaseKeyAlias)
                keyPassword = requireNotNull(releaseKeyPassword)
                enableV1Signing = true
                enableV2Signing = true
            }
        }
    }

    buildTypes {
        debug {
            // Sign debug builds with the release key when available so data is preserved across installs
            if (hasReleaseSigning) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
        release {
            isMinifyEnabled = false
            if (hasReleaseSigning) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_17)
    }
}

dependencies {
    implementation(project(":core"))

    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.material:material:1.12.0")
    implementation("androidx.constraintlayout:constraintlayout:2.1.4")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.4")
    implementation("androidx.security:security-crypto:1.1.0-alpha06")
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
}
