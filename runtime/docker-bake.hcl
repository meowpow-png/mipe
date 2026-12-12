group "default" {
  targets = [
    "runtime",
    "test",
    "codex",
    "claude",
    "codex-java",
    "claude-java",
    "codex-web",
    "claude-web"
  ]
}

variable "CODEX_VERSION" {
  default = "0.147.0"
}

variable "CLAUDE_VERSION" {
  default = "2.1.224"
}

variable "NODE_VERSION" {
  default = "22.23.1"
}

variable "GIT_VERSION" {
  default = "1:2.39.5-0+deb12u3"
}

variable "TEMURIN_21_JDK_VERSION" {
  default = "21.0.11.0.0+10-1"
}

variable "CHROMIUM_VERSION" {
  default = "151.0.7922.71-1~deb12u1"
}

variable "CHROMIUM_SNAPSHOT" {
  default = "20260801T000000Z"
}

variable "PLAYWRIGHT_MCP_VERSION" {
  default = "0.0.79"
}

variable "VERSION" {
  default = "dev"
}

variable "SOURCE_DATE_EPOCH" {
  default = "1784448885"
}

target "runtime" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "runtime"
  tags = ["mipe-runtime:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
  }
}

target "test" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "test"
  tags = ["mipe-runtime-test:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    LOCAL_UID = "1000"
    LOCAL_GID = "1000"
  }
}

target "node-base" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "node-base"

  args = {
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
  }
}

target "java-base" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "java-base"

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    TEMURIN_21_JDK_VERSION = TEMURIN_21_JDK_VERSION
  }
}

target "web-base" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "web-base"

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CHROMIUM_VERSION = CHROMIUM_VERSION
    CHROMIUM_SNAPSHOT = CHROMIUM_SNAPSHOT
    PLAYWRIGHT_MCP_VERSION = PLAYWRIGHT_MCP_VERSION
  }
}

target "codex" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "codex"
  tags = ["mipe-runtime-codex:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CODEX_VERSION = CODEX_VERSION
  }
}

target "claude" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "claude"
  tags = ["mipe-runtime-claude:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CLAUDE_VERSION = CLAUDE_VERSION
  }
}

target "codex-java" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "codex-java"
  tags = ["mipe-runtime-codex-java:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CODEX_VERSION = CODEX_VERSION
    TEMURIN_21_JDK_VERSION = TEMURIN_21_JDK_VERSION
  }
}

target "claude-java" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "claude-java"
  tags = ["mipe-runtime-claude-java:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CLAUDE_VERSION = CLAUDE_VERSION
    TEMURIN_21_JDK_VERSION = TEMURIN_21_JDK_VERSION
  }
}

target "codex-web" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "codex-web"
  tags = ["mipe-runtime-codex-web:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CODEX_VERSION = CODEX_VERSION
    CHROMIUM_VERSION = CHROMIUM_VERSION
    CHROMIUM_SNAPSHOT = CHROMIUM_SNAPSHOT
    PLAYWRIGHT_MCP_VERSION = PLAYWRIGHT_MCP_VERSION
  }
}

target "claude-web" {
  context = "."
  dockerfile = "docker/Dockerfile"
  target = "claude-web"
  tags = ["mipe-runtime-claude-web:local"]

  args = {
    VERSION = VERSION
    SOURCE_DATE_EPOCH = SOURCE_DATE_EPOCH
    NODE_VERSION = NODE_VERSION
    GIT_VERSION = GIT_VERSION
    CLAUDE_VERSION = CLAUDE_VERSION
    CHROMIUM_VERSION = CHROMIUM_VERSION
    CHROMIUM_SNAPSHOT = CHROMIUM_SNAPSHOT
    PLAYWRIGHT_MCP_VERSION = PLAYWRIGHT_MCP_VERSION
  }
}
