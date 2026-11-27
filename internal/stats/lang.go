package stats

import (
	"path"
	"strings"
)

var extLang = map[string]string{
	".go": "Go", ".rs": "Rust", ".zig": "Zig", ".c": "C", ".h": "C",
	".cc": "C++", ".cpp": "C++", ".cxx": "C++", ".hpp": "C++", ".hh": "C++",
	".cs": "C#", ".razor": "C#", ".cshtml": "C#", ".fs": "F#", ".vb": "Visual Basic",
	".java": "Java", ".kt": "Kotlin", ".kts": "Kotlin", ".scala": "Scala", ".groovy": "Groovy",
	".gradle": "Gradle", ".clj": "Clojure", ".swift": "Swift", ".m": "Objective-C", ".mm": "Objective-C",
	".dart": "Dart", ".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".ts": "TypeScript", ".tsx": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript",
	".vue": "Vue", ".svelte": "Svelte", ".astro": "Astro",
	".html": "HTML", ".htm": "HTML", ".css": "CSS", ".scss": "SCSS", ".sass": "SCSS", ".less": "Less",
	".py": "Python", ".ipynb": "Jupyter", ".rb": "Ruby", ".php": "PHP", ".pl": "Perl", ".lua": "Lua",
	".ex": "Elixir", ".exs": "Elixir", ".erl": "Erlang", ".hs": "Haskell", ".ml": "OCaml",
	".r": "R", ".jl": "Julia", ".sol": "Solidity", ".nim": "Nim", ".cr": "Crystal", ".v": "V",
	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell", ".fish": "Shell", ".ps1": "PowerShell",
	".sql": "SQL", ".graphql": "GraphQL", ".gql": "GraphQL", ".proto": "Protobuf", ".prisma": "Prisma",
	".tf": "Terraform", ".hcl": "HCL", ".nix": "Nix", ".vim": "Vim Script", ".el": "Emacs Lisp",
	".md": "Markdown", ".mdx": "Markdown", ".rst": "reStructuredText", ".tex": "TeX", ".txt": "Text",
	".json": "JSON", ".yaml": "YAML", ".yml": "YAML", ".toml": "TOML", ".xml": "XML", ".csv": "CSV",
}

var nameLang = map[string]string{
	"Dockerfile": "Dockerfile", "Containerfile": "Dockerfile", "Makefile": "Makefile",
	"CMakeLists.txt": "CMake", "Justfile": "Just", "Jenkinsfile": "Groovy",
}

// Language guesses a file's language from its name, or "" if unknown.
func Language(p string) string {
	base := path.Base(p)
	if l, ok := nameLang[base]; ok {
		return l
	}
	return extLang[strings.ToLower(path.Ext(base))]
}

var noiseFiles = map[string]bool{
	"go.sum": true, "package-lock.json": true, "npm-shrinkwrap.json": true, "yarn.lock": true,
	"pnpm-lock.yaml": true, "bun.lock": true, "bun.lockb": true, "Cargo.lock": true,
	"poetry.lock": true, "Pipfile.lock": true, "uv.lock": true, "composer.lock": true,
	"Gemfile.lock": true, "mix.lock": true, "pubspec.lock": true, "Podfile.lock": true,
	"flake.lock": true, "packages.lock.json": true,
}

var noiseSuffixes = []string{
	".lock", ".min.js", ".min.css", ".map", ".snap",
	".pb.go", ".pb.gw.go", "_pb2.py", ".g.dart", ".freezed.dart",
}

var noiseDirs = []string{"node_modules", "vendor", "dist", ".next", "__snapshots__"}

// IsNoise reports whether a path is generated or vendored, so its lines
// would only inflate the numbers (lock files, minified bundles, vendor/…).
func IsNoise(p string) bool {
	if noiseFiles[path.Base(p)] {
		return true
	}
	for _, s := range noiseSuffixes {
		if strings.HasSuffix(p, s) {
			return true
		}
	}
	for _, d := range noiseDirs {
		if strings.HasPrefix(p, d+"/") || strings.Contains(p, "/"+d+"/") {
			return true
		}
	}
	return false
}
