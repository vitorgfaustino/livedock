plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "app.livedock.android"
    compileSdk = 35

    defaultConfig {
        applicationId = "app.livedock.android"
        minSdk = 31
        targetSdk = 34
        versionCode = 4
        versionName = "0.1.0-beta.1"
        testInstrumentationRunner = "app.livedock.android.CredentialInstrumentation"
    }

    buildTypes {
        debug {
            isMinifyEnabled = false
            // Identidade separada para builds locais; nunca colide com o pacote oficial.
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            // A release oficial é assinada fora do Gradle, pelo proprietário, com a
            // chave de release. Nunca usar a chave debug como fallback.
            signingConfig = null
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("androidx.media3:media3-exoplayer:1.8.0")
    implementation("androidx.media3:media3-exoplayer-rtsp:1.8.0")
    testImplementation("junit:junit:4.13.2")
}
