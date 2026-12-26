plugins {
    kotlin("jvm") version "2.2.0"
}

dependencies {
    implementation("network.lightsail:stellar-sdk:4.0.1")
    // implementation("network.lightsail:stellar-sdk:6.0.0")
    testImplementation("network.lightsail:stellar-sdk:6.+")
}
