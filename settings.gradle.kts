rootProject.name = "helm4j"

include(
    "helm4j",
    "helm4j-natives",
    "helm4j-samples",
)

buildCache {
    local {
        isEnabled = true
    }
}
