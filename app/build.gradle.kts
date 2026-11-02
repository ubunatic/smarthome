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
// Release signing is only available when all four values are set AND the store file exists.
// A configured but missing keystore must not break debug builds.
val hasReleaseSigning = listOf(
    releaseStoreFile,
    releaseStorePassword,
    releaseKeyAlias,
    releaseKeyPassword,
).all { !it.isNullOrBlank() } && file(releaseStoreFile!!).exists()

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
            // Debug is always signed with Gradle's ~/.android/debug.keystore and never uses the release key.
            // The .debug suffix gives it its own appId, so it installs side by side with the release app.
            applicationIdSuffix = ".debug"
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

    lint {
        // minSdk is 26 and devices below API 33 lack many Java 9+ APIs (for example
        // CompletableFuture.exceptionallyCompose). Keep NewApi an error so `make check` fails on them.
        error += "NewApi"
        abortOnError = true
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

// Fail release packaging clearly instead of silently producing an unsigned APK/AAB when the
// release keystore is not configured. Runs in the task action, so it is configuration-cache safe.
tasks.configureEach {
    if (name == "packageRelease" || name == "bundleRelease") {
        doFirst {
            if (!hasReleaseSigning) {
                throw GradleException(
                    "Release signing is not configured: set SMARTHOME_RELEASE_STORE_FILE, " +
                        "SMARTHOME_RELEASE_STORE_PASSWORD, SMARTHOME_RELEASE_KEY_ALIAS and " +
                        "SMARTHOME_RELEASE_KEY_PASSWORD, and make sure the keystore file exists. " +
                        "See docs/Release.md. Debug builds (make install) do not need it.",
                )
            }
        }
    }
}
