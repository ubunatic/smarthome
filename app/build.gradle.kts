import org.jetbrains.kotlin.gradle.dsl.JvmTarget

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
        versionCode = 1
        versionName = "0.1.0-phase1"
    }

    buildFeatures {
        viewBinding = true
        buildConfig = true
    }

    buildTypes {
        debug {
            val fritzConfigFile = File(System.getProperty("user.home"), ".config/smarthome/fritzbox.json")
            var devUser = ""
            var devPass = ""
            if (fritzConfigFile.exists()) {
                val content = fritzConfigFile.readText()
                val userMatch = Regex("\"user\"\\s*:\\s*\"([^\"]+)\"").find(content)
                val passMatch = Regex("\"pass\"\\s*:\\s*\"([^\"]+)\"").find(content)
                if (userMatch != null) devUser = userMatch.groupValues[1]
                if (passMatch != null) devPass = passMatch.groupValues[1]
            }
            buildConfigField("String", "DEV_FRITZ_USER", "\"$devUser\"")
            buildConfigField("String", "DEV_FRITZ_PASS", "\"$devPass\"")
        }
        release {
            isMinifyEnabled = false
            buildConfigField("String", "DEV_FRITZ_USER", "\"\"")
            buildConfigField("String", "DEV_FRITZ_PASS", "\"\"")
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
}
