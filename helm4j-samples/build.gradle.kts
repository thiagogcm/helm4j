plugins {
    application
    alias(libs.plugins.graalvmNative)
}

repositories {
    mavenCentral()
}

java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(25)
    }
}

dependencies {
    implementation(project(":helm4j"))
    implementation(libs.slf4j.api)

    // The logging backend of the samples. Helm4J itself logs through System.Logger.
    runtimeOnly(platform(libs.log4j.bom))
    runtimeOnly(libs.log4j.core)
    runtimeOnly(libs.log4j.slf4j2.impl)
}

application {
    mainModule = "dev.nthings.helm4j.samples"
    mainClass = "dev.nthings.helm4j.samples.SamplesApp"
    applicationDefaultJvmArgs = listOf("--enable-native-access=dev.nthings.helm4j")
}

val helloChart = layout.projectDirectory.dir("src/main/resources/charts/hello-world")

tasks.named<JavaExec>("run") {
    // NativeLibrary resolves libhelm4j.so relative to the working directory; the
    // repo-root layout (libhelm4j/libhelm4j.so) is the development default.
    workingDir = rootProject.projectDir
    systemProperty("helm4j.samples.chart", helloChart.asFile.absolutePath)
}

// No module requires the logging backend, so --add-modules names it.
val jlinkModulesDir = layout.buildDirectory.dir("jlink-modules")
val jlinkImageDir = layout.buildDirectory.dir("jlink/hello-helm")

val stageJlinkModules = tasks.register<Sync>("stageJlinkModules") {
    group = "distribution"
    description = "Stages modular jars (runtime classpath + own jar) for jlink."
    from(configurations.named("runtimeClasspath"))
    from(tasks.named<Jar>("jar"))
    into(jlinkModulesDir)
}

val jlink = tasks.register<Exec>("jlink") {
    group = "distribution"
    description = "Builds a self-contained runtime image for the sample app via jlink."
    dependsOn(stageJlinkModules)

    val launcher = javaToolchains.launcherFor(java.toolchain)
    val jlinkExecutable = launcher.map {
        it.metadata.installationPath.file("bin/jlink").asFile.absolutePath
    }
    val jmodsDir = launcher.map {
        it.metadata.installationPath.dir("jmods").asFile.absolutePath
    }
    val outputDir = jlinkImageDir.map { it.asFile }
    val modulesDir = jlinkModulesDir.map { it.asFile }

    inputs.dir(modulesDir)
    outputs.dir(outputDir)

    doFirst {
        // jlink refuses to overwrite an existing output directory.
        outputDir.get().deleteRecursively()
        executable = jlinkExecutable.get()
        val modulePath = buildList {
            add(modulesDir.get().absolutePath)
            // Temurin ships without jmods; jlink falls back to run-time image linking.
            val jmods = File(jmodsDir.get())
            if (jmods.isDirectory) add(jmods.absolutePath)
        }.joinToString(File.pathSeparator)
        args(
            "--module-path",
            modulePath,
            "--add-modules",
            // java.naming is an optional dependency of log4j-core; include it to avoid a JNDI warning.
            "dev.nthings.helm4j.samples,org.apache.logging.log4j.core," +
                "org.apache.logging.log4j.slf4j2.impl,java.naming",
            "--add-options=--enable-native-access=dev.nthings.helm4j",
            "--launcher",
            "hello-helm=dev.nthings.helm4j.samples/dev.nthings.helm4j.samples.SamplesApp",
            "--no-header-files",
            "--no-man-pages",
            "--strip-debug",
            "--compress",
            "zip-6",
            "--output",
            outputDir.get().absolutePath,
        )
    }

    // Placeholder so Exec validation passes; the real path is set in doFirst.
    executable = "jlink"
}

// Invokes bin/java directly rather than bin/hello-helm because the jlink launcher
// splices "$@" after `-m`, turning any args into program arguments instead of JVM
// options — so passing `-Dprop=value` to the launcher does not set a system property.
val runJlink = tasks.register<Exec>("runJlink") {
    group = "application"
    description = "Runs the jlink-produced image against the bundled chart."
    dependsOn(jlink)

    val javaFile = jlinkImageDir.map { it.file("bin/java").asFile }
    inputs.file(javaFile)
    workingDir = rootProject.projectDir

    doFirst {
        executable = javaFile.get().absolutePath
        args(
            "-Dhelm4j.samples.chart=${helloChart.asFile.absolutePath}",
            "-Dhelm4j.library.path=${rootProject.projectDir}/libhelm4j",
            "-m",
            "dev.nthings.helm4j.samples/dev.nthings.helm4j.samples.SamplesApp",
        )
    }

    // Placeholder so Exec validation passes; the real path is set in doFirst.
    executable = "java"
}

// Native image build. The graalvm-buildtools plugin reads the entry point from
// the application{} block above, so the same configuration drives `gradle run`
// and `gradle nativeCompile`.
graalvmNative {
    binaries {
        named("main") {
            imageName = "hello-helm"
            sharedLibrary = false
            verbose = false
            // The Substrate launcher honours -Dprop=value; pipe the chart path and
            // libhelm4j.so location through the same system properties used on HotSpot.
            runtimeArgs.addAll(
                "-Dhelm4j.samples.chart=${helloChart.asFile.absolutePath}",
                "-Dhelm4j.library.path=${rootProject.projectDir}/libhelm4j",
            )
            buildArgs.addAll(
                // FFM downcall handles are restricted-access. native-image flattens
                // the modular layout to a single classpath, so ALL-UNNAMED is what
                // the substrate launcher checks against at runtime.
                "--enable-native-access=ALL-UNNAMED",
                "-H:+UnlockExperimentalVMOptions",
                "-H:+ReportExceptionStackTraces",
            )
        }
    }

    // Helm4J carries the metadata for its own foreign calls and JSON payloads.
    // The reachability-metadata repository covers the third-party libraries.
    metadataRepository {
        enabled = true
    }
}
