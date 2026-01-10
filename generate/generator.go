package generate

import (
	"fmt"

	"github.com/NealST/repo2skills/generate/analysis"
	"github.com/NealST/repo2skills/generate/config"
	"github.com/NealST/repo2skills/generate/engineer_config/package_json"
	"github.com/NealST/repo2skills/generate/engineer_config/ts_config"
	"github.com/NealST/repo2skills/generate/git"
	"github.com/NealST/repo2skills/generate/llm"
	"github.com/NealST/repo2skills/generate/model"
	"github.com/NealST/repo2skills/generate/reconnaissance"
	"github.com/NealST/repo2skills/generate/state"
	"github.com/NealST/repo2skills/generate/synthesis"
	"github.com/NealST/repo2skills/generate/topology"
)

func GenerateSourceCodeSkills(repoPath string, appConfig *config.AppConfig, forceFull bool) {
	fmt.Println("🚀 Starting Hub & Spoke Skills Generation...")

	// Init LLM Client
	var llmClient llm.Client
	if appConfig.LLM.Enabled {
		fmt.Printf("🤖 Initializing LLM Client (%s: %s)...\n", appConfig.LLM.Provider, appConfig.LLM.Model)
		var err error
		llmClient, err = llm.NewClient(appConfig.LLM)
		if err != nil {
			fmt.Printf("⚠️ Failed to initialize LLM client: %v. Proceeding without AI summaries.\n", err)
		}
	} else {
		fmt.Println("🤖 LLM Disabled. Skipping AI summaries.")
	}

	// Stage 1: Global Reconnaissance
	fmt.Println("🔍 Stage 1: Global Reconnaissance...")
	ctx, err := reconnaissance.ParseProjectConfig(repoPath)
	if err != nil {
		fmt.Printf("❌ Failed to parse project config: %v\n", err)
		return
	}
	fmt.Printf("   -> Detected: %s (%s), Framework: %s\n", ctx.Language, ctx.BuildTool, ctx.Framework)

	// Stage 2: Architecture Topology
	fmt.Println("🗺️ Stage 2: Architecture Topology...")
	modules, err := topology.MapArchitecture(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to map architecture: %v\n", err)
		return
	}
	fmt.Printf("   -> Identified %d modules\n", len(modules))

	// Incremental Generation Logic
	var modulesToProcess []*model.Module
	var currentState *state.State
	var headHash string

	// Try to load state
	currentState, err = state.LoadState(repoPath)
	if err != nil {
		fmt.Printf("⚠️ Failed to load state: %v. Proceeding with full generation.\n", err)
	}

	// Get current HEAD
	headHash, err = git.GetHeadCommitHash(repoPath)
	if err != nil {
		fmt.Printf("⚠️ Failed to get HEAD commit: %v. Proceeding with full generation.\n", err)
	}

	if !forceFull && currentState != nil && currentState.LastCommitHash != "" && headHash != "" {
		fmt.Printf("🔄 Checking for changes since %s...\n", currentState.LastCommitHash)
		changedFiles, err := git.GetChangedFiles(repoPath, currentState.LastCommitHash, headHash)
		if err != nil {
			fmt.Printf("⚠️ Failed to get changed files: %v. Proceeding with full generation.\n", err)
			modulesToProcess = modules
		} else {
			if len(changedFiles) == 0 {
				fmt.Println("✅ No changes detected. Skipping generation.")
				return
			}

			fmt.Printf("   -> Detected %d changed files\n", len(changedFiles))

			// Filter modules
			// Simple logic: if any file in the module starts with the module path, it's changed.
			// Or if the module path is "." (root), it might match everything?
			// We need to be careful. Modules have a list of Files.
			// But checking against file list is expensive if we have to iterate all.
			// Let's use the module.Files list if available, or path prefix.
			// Topology mapArchitecture fills module.Files.

			// Create a set of changed files for O(1) lookup
			changedFileSet := make(map[string]bool)
			for _, f := range changedFiles {
				changedFileSet[f] = true
			}

			for _, mod := range modules {
				isChanged := false
				for _, file := range mod.Files {
					// mod.Files are relative paths? Let's check topology.
					// Assuming they are relative to repo root.
					if changedFileSet[file] {
						isChanged = true
						break
					}
				}
				if isChanged {
					modulesToProcess = append(modulesToProcess, mod)
				}
			}

			if len(modulesToProcess) == 0 {
				fmt.Println("✅ Changes detected but no modules affected (maybe only config files?). Skipping generation.")
				// We should still update state? Yes, otherwise we will process these changes again next time.
			} else {
				fmt.Printf("   -> Regenerating %d/%d modules\n", len(modulesToProcess), len(modules))
			}
		}
	} else {
		if forceFull {
			fmt.Println("Force flag set. Running full generation.")
		} else {
			fmt.Println("No previous state found. Running full generation.")
		}
		modulesToProcess = modules
	}

	if len(modulesToProcess) > 0 {
		// Stage 3: Source Code Parsing
		fmt.Println("🧠 Stage 3: Source Code Parsing...")
		if err = analysis.ParseModules(modulesToProcess); err != nil {
			fmt.Printf("❌ Failed to parse source code: %v\n", err)
			// Continue anyway, maybe partial results
		}

		// Stage 4: Synthesis & Rendering
		fmt.Println("✍️ Stage 4: Synthesis & Rendering...")

		// Generate Hub (Always regenerate Hub if any module changed, or maybe only if Hub changed?
		// Hub contains links to Spokes. If Spoke list doesn't change, Hub might be same.
		// But Hub also contains summary.
		// For simplicity, let's regenerate Hub if we are regenerating anything.
		// Or maybe we should pass all modules to GenerateHub but only some to GenerateSpokes?
		// GenerateHub uses `modules` slice. If we pass `modulesToProcess`, it might miss unchanged modules in the Hub list.
		// So we should pass ALL modules to GenerateHub, but maybe it doesn't need to re-analyze them?
		// GenerateHub just lists them.
		if err := synthesis.GenerateHub(ctx, modules); err != nil {
			fmt.Printf("❌ Failed to generate Hub: %v\n", err)
		} else {
			fmt.Println("   -> Generated PROJECT_SKILLS.md")
		}

		// Generate Spokes (Only for changed modules)
		if err := synthesis.GenerateSpokes(ctx, modulesToProcess, llmClient); err != nil {
			fmt.Printf("❌ Failed to generate Spokes: %v\n", err)
		} else {
			fmt.Println("   -> Generated skills/ modules")
		}
	}

	// Update State
	if headHash != "" {
		newState := &state.State{
			LastCommitHash: headHash,
		}
		if err := state.SaveState(repoPath, newState); err != nil {
			fmt.Printf("⚠️ Failed to save state: %v\n", err)
		} else {
			fmt.Println("💾 State saved.")
		}
	}

	// Generate Config Skills (Frontend specific for now)
	if ctx.BuildTool == "npm" || ctx.BuildTool == "pnpm" || ctx.BuildTool == "yarn" {
		fmt.Println("   -> Generating package.json skills...")
		package_json.GeneratePackageJsonSkills(repoPath, appConfig.InternalPackageScope)
	}
	if ctx.Language == "TypeScript" || ctx.Language == "JavaScript" { // Check for tsconfig?
		fmt.Println("   -> Generating tsconfig.json skills...")
		if err := ts_config.GenerateTSConfigSkill(repoPath); err != nil {
			fmt.Printf("      ⚠️ Failed to generate tsconfig skill: %v\n", err)
		}
	}

	fmt.Println("✅ Done!")
}
