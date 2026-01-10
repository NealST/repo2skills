# Repo2Skills (r2s)

**Repo2Skills (r2s)** is a powerful CLI tool designed to generate comprehensive "skills" documentation for your repository. It analyzes your codebase and creates structured Markdown files that describe the project's architecture, dependencies, configuration, and core logic. These "skills" are optimized for consumption by AI agents, enabling them to better understand and work with your code.

## Features

-   **Automated Skills Generation**: Generates a `PROJECT_SKILLS.md` hub and detailed module-specific skills.
-   **Incremental Generation**: Uses Git to detect changes and only regenerates documentation for modified parts of the codebase, saving time and resources.
-   **Dependency Analysis**:
    -   Parses `package.json` to extract dependencies, scripts, and workspaces.
    -   Supports internal package scopes (e.g., `@ali`) with special handling for enterprise environments.
    -   Auto-detects scoped dependencies during configuration.
-   **Configuration Management**:
    -   Interactive TUI wizard (`r2s config`) for easy setup.
    -   Supports LLM integration (Ollama, OpenAI) for semantic code summarization.
-   **AI-Native Output**: Generates documentation following `AGENTS.md` best practices, including Persona, Dos and Don'ts, and Boundaries.

## Installation

### Method 1: Using `go install` (Recommended for Go users)

```bash
go install github.com/NealST/repo2skills@latest
```

This will install the `r2s` binary to your `$GOPATH/bin` directory (usually `~/go/bin`). Make sure this directory is in your `PATH`.

> [!NOTE]
> This requires the project to be available at the specified URL. If you are developing locally, use the "Build from Source" method.

### Method 2: Build from Source

If you want to build the latest version from source:

```bash
# Clone the repository
git clone https://github.com/NealST/repo2skills.git
cd repo2skills

# Build the binary
go build -o r2s .

# (Optional) Move the binary to a directory in your PATH
sudo mv r2s /usr/local/bin/
# Or for user-only installation:
# mv r2s ~/bin/  # Make sure ~/bin is in your PATH
```

### Method 3: Download Pre-built Binaries

Pre-built binaries for various platforms will be available in the [Releases](https://github.com/NealST/repo2skills/releases) page (coming soon).

1. Download the appropriate binary for your platform
2. Extract the archive
3. Move the binary to a directory in your `PATH`

## Usage

### 1. Configuration

Run the interactive setup wizard to configure the tool:

```bash
r2s config
```

This will guide you through:
-   Enabling/Disabling LLM summarization.
-   Selecting an LLM provider (Ollama or OpenAI).
-   Setting the internal package scope (e.g., `@ali`).

### 2. Generate Skills

Run the generator in your project root:

```bash
r2s generate
```

Options:
-   `--force`, `-f`: Force full regeneration of all skills, ignoring incremental checks.
-   `--internal-package-scope`: Override the configured internal package scope (e.g., `--internal-package-scope="@myorg"`).

### 3. Output

The tool generates a `reposkills` directory in your project root:

```
reposkills/
├── PROJECT_SKILLS.md       # The main entry point (Hub)
├── skills/                 # Detailed skills for each module (Spokes)
└── configuration/          # Configuration skills (package.json, tsconfig.json)
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License.
