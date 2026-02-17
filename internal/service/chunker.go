package service

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/arsyakaukabi/ai-cad/internal/models"
)

var supportedExtensions = map[string]string{
	".go":         "go",
	".py":         "python",
	".js":         "javascript",
	".ts":         "typescript",
	".jsx":        "javascript",
	".tsx":        "typescript",
	".yaml":       "yaml",
	".yml":        "yaml",
	".json":       "json",
	".sql":        "sql",
	".sh":         "shell",
	".bash":       "shell",
	".tf":         "terraform",
	".hcl":        "hcl",
	".rs":         "rust",
	".java":       "java",
	".rb":         "ruby",
	".php":        "php",
	".c":          "c",
	".cpp":        "cpp",
	".h":          "c",
	".hpp":        "cpp",
	".cs":         "csharp",
	".swift":      "swift",
	".kt":         "kotlin",
	".scala":      "scala",
	".lua":        "lua",
	".r":          "r",
	".toml":       "toml",
	".ini":        "ini",
	".cfg":        "config",
	".conf":       "config",
	".env":        "env",
	".proto":      "protobuf",
	".graphql":    "graphql",
	".gql":        "graphql",
	".css":        "css",
	".scss":       "scss",
	".html":       "html",
	".xml":        "xml",
	".md":         "markdown",
	".txt":        "text",
	".Dockerfile": "dockerfile",
}

var skipDirs = map[string]bool{
	"vendor":        true,
	"node_modules":  true,
	".git":          true,
	"__pycache__":   true,
	".idea":         true,
	".vscode":       true,
	".terraform":    true,
	"dist":          true,
	"build":         true,
	"bin":           true,
	"target":        true,
	".next":         true,
	".cache":        true,
}

var skipFiles = map[string]bool{
	"go.sum":            true,
	"package-lock.json": true,
	"yarn.lock":         true,
	"pnpm-lock.yaml":   true,
	"Cargo.lock":        true,
	"poetry.lock":       true,
	"Gemfile.lock":      true,
	"composer.lock":     true,
}

func detectLanguage(filePath string) (string, bool) {
	base := filepath.Base(filePath)

	// Check special filenames
	if base == "Dockerfile" || strings.HasPrefix(base, "Dockerfile.") {
		return "dockerfile", true
	}
	if base == "Makefile" || base == "makefile" {
		return "makefile", true
	}

	ext := filepath.Ext(filePath)
	lang, ok := supportedExtensions[ext]
	return lang, ok
}

func shouldSkipPath(path string) bool {
	base := filepath.Base(path)

	// Skip hidden files/dirs (except specific ones)
	if strings.HasPrefix(base, ".") && base != ".env" && base != ".env.example" {
		return true
	}

	// Skip known dirs
	if skipDirs[base] {
		return true
	}

	// Skip known files
	if skipFiles[base] {
		return true
	}

	// Skip minified files
	if strings.HasSuffix(base, ".min.js") || strings.HasSuffix(base, ".min.css") {
		return true
	}

	return false
}

func isBinaryFile(content []byte) bool {
	checkLen := 512
	if len(content) < checkLen {
		checkLen = len(content)
	}
	return bytes.Contains(content[:checkLen], []byte{0})
}

// chunkGoFile parses a Go file using AST and extracts functions and structs as chunks.
func chunkGoFile(filePath, repoName string, content []byte) []*models.CodeChunk {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		// Fall back to line-based chunking if parse fails
		return chunkByLines(filePath, repoName, "go", content, 60)
	}

	lines := strings.Split(string(content), "\n")
	var chunks []*models.CodeChunk

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			chunk := extractFuncChunk(fset, d, lines, filePath, repoName)
			if chunk != nil {
				chunks = append(chunks, chunk)
			}

		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if _, isStruct := ts.Type.(*ast.StructType); isStruct {
						chunk := extractStructChunk(fset, d, ts, lines, filePath, repoName)
						if chunk != nil {
							chunks = append(chunks, chunk)
						}
					}
				}
			}
		}
	}

	// If no functions/structs found, fall back to file-level chunk
	if len(chunks) == 0 {
		return chunkByLines(filePath, repoName, "go", content, 60)
	}

	return chunks
}

func extractFuncChunk(fset *token.FileSet, fn *ast.FuncDecl, lines []string, filePath, repoName string) *models.CodeChunk {
	startPos := fset.Position(fn.Pos())
	endPos := fset.Position(fn.End())

	startLine := startPos.Line
	endLine := endPos.Line

	if startLine < 1 || endLine > len(lines) {
		return nil
	}

	text := strings.Join(lines[startLine-1:endLine], "\n")

	name := fn.Name.Name
	metadata := map[string]any{}

	// Include receiver info for methods
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		recv := fn.Recv.List[0]
		var recvType string
		switch t := recv.Type.(type) {
		case *ast.StarExpr:
			if ident, ok := t.X.(*ast.Ident); ok {
				recvType = "*" + ident.Name
			}
		case *ast.Ident:
			recvType = t.Name
		}
		if recvType != "" {
			metadata["receiver"] = recvType
			name = recvType + "." + name
		}
	}

	// Include exported status
	metadata["exported"] = ast.IsExported(fn.Name.Name)

	return &models.CodeChunk{
		RepoName:  repoName,
		FilePath:  filePath,
		Language:  "go",
		ChunkType: models.ChunkTypeFunction,
		ChunkName: name,
		ChunkText: text,
		StartLine: startLine,
		EndLine:   endLine,
		Metadata:  metadata,
	}
}

func extractStructChunk(fset *token.FileSet, genDecl *ast.GenDecl, ts *ast.TypeSpec, lines []string, filePath, repoName string) *models.CodeChunk {
	startPos := fset.Position(genDecl.Pos())
	endPos := fset.Position(genDecl.End())

	startLine := startPos.Line
	endLine := endPos.Line

	if startLine < 1 || endLine > len(lines) {
		return nil
	}

	text := strings.Join(lines[startLine-1:endLine], "\n")

	st := ts.Type.(*ast.StructType)
	metadata := map[string]any{
		"exported":    ast.IsExported(ts.Name.Name),
		"field_count": len(st.Fields.List),
	}

	return &models.CodeChunk{
		RepoName:  repoName,
		FilePath:  filePath,
		Language:  "go",
		ChunkType: models.ChunkTypeStruct,
		ChunkName: ts.Name.Name,
		ChunkText: text,
		StartLine: startLine,
		EndLine:   endLine,
		Metadata:  metadata,
	}
}

// chunkByLines splits file content into chunks of maxLines each,
// preferring to split on blank lines for better semantic boundaries.
func chunkByLines(filePath, repoName, language string, content []byte, maxLines int) []*models.CodeChunk {
	lines := strings.Split(string(content), "\n")
	if len(lines) == 0 {
		return nil
	}

	// Small files: single chunk
	if len(lines) <= maxLines {
		return []*models.CodeChunk{{
			RepoName:  repoName,
			FilePath:  filePath,
			Language:  language,
			ChunkType: models.ChunkTypeFile,
			ChunkName: filepath.Base(filePath),
			ChunkText: string(content),
			StartLine: 1,
			EndLine:   len(lines),
		}}
	}

	var chunks []*models.CodeChunk
	chunkStart := 0

	for chunkStart < len(lines) {
		chunkEnd := chunkStart + maxLines
		if chunkEnd > len(lines) {
			chunkEnd = len(lines)
		}

		// Try to find a blank line near the end to split on
		if chunkEnd < len(lines) {
			bestSplit := chunkEnd
			for i := chunkEnd; i > chunkEnd-15 && i > chunkStart; i-- {
				if strings.TrimSpace(lines[i-1]) == "" {
					bestSplit = i
					break
				}
			}
			chunkEnd = bestSplit
		}

		text := strings.Join(lines[chunkStart:chunkEnd], "\n")
		if strings.TrimSpace(text) != "" {
			chunks = append(chunks, &models.CodeChunk{
				RepoName:  repoName,
				FilePath:  filePath,
				Language:  language,
				ChunkType: models.ChunkTypeBlock,
				ChunkName: filepath.Base(filePath),
				ChunkText: text,
				StartLine: chunkStart + 1,
				EndLine:   chunkEnd,
			})
		}

		chunkStart = chunkEnd
	}

	return chunks
}
