plugins {
    `java-library`
    jacoco
    alias(libs.plugins.spotless)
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
    api(libs.jspecify)

    implementation(platform(libs.jackson.bom))
    implementation(libs.jackson.databind)
}

testing {
    suites {
        withType<JvmTestSuite>().configureEach {
            useJUnitJupiter(libs.versions.junit)
            dependencies {
                runtimeOnly(project(":helm4j-natives"))
            }
        }

        // Needs a cluster and the Helm CLI, so `check` leaves it out. Run it with `just cluster-test`.
        register<JvmTestSuite>("clusterTest") {
            dependencies {
                implementation(project())
            }
            targets.configureEach {
                testTask {
                    doNotTrackState("The result depends on the cluster.")
                }
            }
        }
    }
}

tasks.withType<Test>().configureEach {
    // The tests run on the class path.
    jvmArgs("--enable-native-access=ALL-UNNAMED")

    // Keep the tests away from the developer's Helm configuration and cluster.
    val helmHome = temporaryDir.resolve("helm")
    environment("HELM_CONFIG_HOME", helmHome.resolve("config"))
    environment("HELM_CACHE_HOME", helmHome.resolve("cache"))
    environment("HELM_DATA_HOME", helmHome.resolve("data"))
    environment("KUBECONFIG", file("src/test/resources/kubeconfig"))
}

jacoco {
    toolVersion = libs.versions.jacoco.get()
}

tasks.jacocoTestReport {
    reports {
        xml.required = true
    }
}

spotless {
    java {
        target("src/*/java/**/*.java")

        removeUnusedImports()
        forbidWildcardImports()

        googleJavaFormat(libs.versions.google.java.format.get())
            .reflowLongStrings()
            .formatJavadoc(true)
            .reorderImports(false)

        importOrder(
            "java|javax|jakarta",
            "",
            "com",
            "",
            "dev",
            "",
            "org",
            "",
            "tools",
            "",
            "\\#",
        )

        formatAnnotations()
        trimTrailingWhitespace()
        endWithNewline()
    }
}
