```bash
go install golang.org/x/mobile/cmd/gomobile@latest
```
```bash
gomobile init
```

```bash
gomobile build -target=android -o build/myapp.apk ./
```


____________________________________________________________________________

# Install Android SDK via Homebrew
```bash
brew install --cask android-commandlinetools
```

# android-commandlinetools requires Java. You can install the latest version with:
```bash
brew install --cask temurin
```

# Set environment variables (add to ~/.zshrc or ~/.bash_profile)
```bash
export ANDROID_HOME=$HOME/Library/Android/sdk
```

```bash
export PATH=$PATH:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools
```

# Install required SDK components

```bash
sdkmanager "platform-tools" "platforms;android-33" "build-tools;33.0.0"
```

# Then retry the build
```bash
gomobile build -target=android -o build/myapp.apk ./
```
