plugins {
    kotlin("jvm")
}

dependencies {
    implementation("org.json:json:20240303")
    // WebSocket transport for the real TvSocket implementation. OkHttp is a plain JVM
    // library (no Android SDK dependency, keeps core/ headless-testable) and — unlike
    // java.net.http.WebSocket — is reliably present at runtime down to minSdk 26,
    // including on custom/de-Googled ROMs whose bootclasspath doesn't guarantee every
    // java.net.http class even when they self-report a matching API level.
    implementation("com.squareup.okhttp3:okhttp:4.12.0")

    testImplementation(kotlin("test"))
    testImplementation("org.junit.jupiter:junit-jupiter:5.10.2")
    testImplementation("com.squareup.okhttp3:mockwebserver:4.12.0")
    testImplementation("com.google.zxing:core:3.5.3")
    testImplementation("com.google.zxing:javase:3.5.3")
}

// No jvmToolchain(): core/ is pure JVM with no Android-driven language-level constraint,
// so it compiles/runs with whatever JDK is running Gradle rather than requiring a second,
// specific JDK to be installed (pinning languageVersion = 17 previously broke on a
// machine with only JDK 25 present, and Gradle wasn't configured to auto-download one).
//
// Kotlin 2.0.21 doesn't yet know how to target bytecode for a JDK-25 host directly, so
// pin both the Kotlin and javac output to JVM 21 (a target release the JDK 25 compiler
// can still emit via --release) to keep compileJava/compileKotlin bytecode versions
// consistent without requiring a JDK 21 install.
kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_1_8)
    }
}

java {
    sourceCompatibility = JavaVersion.VERSION_1_8
    targetCompatibility = JavaVersion.VERSION_1_8
}

// core/ runs inside the Android app, and Android runtimes below API 33 lack Java 12+ APIs such as
// CompletableFuture.exceptionallyCompose (minSdk is 26). Android lint never sees this pure JVM module,
// so compile it against the Java 8 API surface and bytecode target: any newer JDK call fails the build.
tasks.named<org.jetbrains.kotlin.gradle.tasks.KotlinCompile>("compileKotlin") {
    compilerOptions {
        freeCompilerArgs.add("-Xjdk-release=8")
    }
}

tasks.test {
    useJUnitPlatform()
}
