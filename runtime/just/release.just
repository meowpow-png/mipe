# Create and push a runtime release
[arg("version", help="Release version without the v prefix")]
release version:
    @git tag -a runtime/v{{version}} -m "Runtime v{{version}}"
    @git push origin refs/tags/runtime/v{{version}}
