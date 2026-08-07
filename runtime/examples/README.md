# Example

A minimal Mipe workspace demonstrating runtime and skill package wiring.
There is no application code here, just configuration.

## Usage

From this directory:

```bash
just claude      # base + Node.js toolchain
just claude-java # + Java toolchain
just claude-web  # + browser automation toolchain
```

Each variant mounts this directory as `/workspace` and 
pulls the same declared skill packages during mipe preparation.
