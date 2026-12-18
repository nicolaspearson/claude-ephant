package editcheck

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type list struct {
	holder string
	kind   string
}

type member struct {
	line int
	name string
}

func declarationLists(content []byte) (map[list][]member, bool) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "", content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, false
	}
	lists := map[list][]member{}
	// A generator's to order.
	if ast.IsGenerated(file) {
		return lists, true
	}
	add := func(key list, name *ast.Ident) {
		if name.Name != "_" {
			lists[key] = append(lists[key], member{line: fileSet.Position(name.Pos()).Line, name: name.Name})
		}
	}
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			if declaration.Recv == nil {
				add(list{kind: "func"}, declaration.Name)
				continue
			}
			if receiver := receiverName(declaration.Recv); receiver != "" {
				add(list{holder: "of " + receiver, kind: "method"}, declaration.Name)
			}
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				var fields *ast.FieldList
				var key list
				switch shape := typeSpec.Type.(type) {
				case *ast.InterfaceType:
					fields, key = shape.Methods, list{holder: "of interface " + typeSpec.Name.Name, kind: "method"}
				case *ast.StructType:
					fields, key = shape.Fields, list{holder: "of " + typeSpec.Name.Name, kind: "field"}
				default:
					continue
				}
				// An embedded field or interface has no name of its own to order by.
				for _, field := range fields.List {
					for _, name := range field.Names {
						add(key, name)
					}
				}
			}
		}
	}
	return lists, true
}

// A nil or empty head, a file HEAD lacks or holds empty, counts every list as sorted.
func misordered(name string, head []byte, content []byte) []Finding {
	after, ok := declarationLists(content)
	if !ok {
		return nil
	}
	var before map[list][]member
	if len(head) > 0 {
		if before, ok = declarationLists(head); !ok {
			return nil
		}
	}
	type misplacement struct {
		line    int
		message string
	}
	var misplaced []misplacement
	for key, members := range after {
		if outOfOrder(before[key]) >= 0 {
			continue
		}
		index := outOfOrder(members)
		if index < 0 {
			continue
		}
		subject := strings.TrimSpace(key.kind + " " + members[index].name + " " + key.holder)
		misplaced = append(misplaced, misplacement{line: members[index].line, message: fmt.Sprintf("%s sits after %s, out of byte order.", subject, members[index-1].name)})
	}
	// Map order would shuffle the hint between runs.
	slices.SortFunc(misplaced, func(a misplacement, b misplacement) int {
		if a.line != b.line {
			return a.line - b.line
		}
		return strings.Compare(a.message, b.message)
	})
	lines := strings.Split(string(content), "\n")
	var found []Finding
	for _, each := range misplaced {
		text := strings.Join(strings.Fields(lines[each.line-1]), " ")
		found = append(found, Finding{Check: CheckOrdering, File: name, Fingerprint: fingerprint(CheckOrdering, each.message, text), Text: fmt.Sprintf("%s:%d: %s", name, each.line, each.message)})
	}
	return found
}

func ordering(ctx context.Context, root string, files []string, deadline time.Time) ([]Finding, string) {
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var found []Finding
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		// Past the deadline git fails, which would read as a file git does not know.
		head, inHead, isNew := headVersion(ctx, root, file)
		if ctx.Err() != nil {
			return nil, CutShort
		}
		if !inHead && !isNew {
			continue
		}
		found = append(found, misordered(filepath.ToSlash(Relative(root, []string{file})[0]), head, content)...)
	}
	return found, Read
}

func outOfOrder(members []member) int {
	for index := 1; index < len(members); index++ {
		if members[index].name < members[index-1].name {
			return index
		}
	}
	return -1
}

func receiverName(receiver *ast.FieldList) string {
	if len(receiver.List) == 0 {
		return ""
	}
	expression := receiver.List[0].Type
	for {
		switch shape := expression.(type) {
		case *ast.Ident:
			return shape.Name
		case *ast.IndexExpr:
			expression = shape.X
		case *ast.IndexListExpr:
			expression = shape.X
		case *ast.ParenExpr:
			expression = shape.X
		case *ast.StarExpr:
			expression = shape.X
		default:
			return ""
		}
	}
}
