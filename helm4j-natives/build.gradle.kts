plugins {
    `java-library`
}

java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(25)
    }
}

// The library comes from `just go-build`, which builds it for the platform of this machine.
val library = rootProject.file("libhelm4j/libhelm4j.so")
val platform = "linux-" + providers.systemProperty("os.arch").get().replace("amd64", "x86_64")

tasks.processResources {
    from(library) {
        into("META-INF/helm4j/$platform")
    }
    doFirst {
        check(library.isFile) { "$library is missing. Run `just go-build` first." }
    }
}

tasks.jar {
    archiveClassifier = platform
}
