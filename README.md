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

```bash
go install github.com/NealST/repo2skills@latest
```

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
