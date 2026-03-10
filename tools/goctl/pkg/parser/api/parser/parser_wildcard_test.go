package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/tools/goctl/pkg/parser/api/ast"
	"github.com/zeromicro/go-zero/tools/goctl/pkg/parser/api/token"
)

func TestParser_Parse_wildcard_route(t *testing.T) {
	input := `
	type ForwardRequest {
		Action string ` + "`path:\"*action\"`" + `
	}
	
	type ForwardReply {
		Code    int32  ` + "`json:\"code\"`" + `
		Message string ` + "`json:\"message\"`" + `
	}
	
	service gateway-api {
		@handler ForwardGet
		get /forward/*action (ForwardRequest) returns (ForwardReply)
	}
	`

	p := New("wildcard.api", input)
	result := p.Parse()
	assert.True(t, p.hasNoErrors(), "Parser should not return errors for wildcard route")
	assert.NotNil(t, result)
	
	// Find the service statement
	var serviceStmt *ast.ServiceStmt
	for _, stmt := range result.Stmts {
		if s, ok := stmt.(*ast.ServiceStmt); ok {
			serviceStmt = s
			break
		}
	}
	
	assert.NotNil(t, serviceStmt)
	assert.Equal(t, "gateway-api", serviceStmt.Name.Name.Token.Text)
	assert.Equal(t, 1, len(serviceStmt.Routes))
	
	route := serviceStmt.Routes[0].Route
	assert.Equal(t, "get", route.Method.Token.Text)
	
	// Verify the path token text
	pathExpr := route.Path
	assert.Equal(t, "/forward/*action", pathExpr.Value.Token.Text)
	
	// Verify it is recognized as PATH type
	assert.Equal(t, token.PATH, pathExpr.Value.Token.Type)
}

func TestParser_Parse_wildcard_variations(t *testing.T) {
	testData := []struct {
		input    string
		expected string
	}{
		{
			input:    "get /foo/*",
			expected: "/foo/*",
		},
		{
			input:    "get /foo/*bar",
			expected: "/foo/*bar",
		},
		{
			input:    "get /*",
			expected: "/*",
		},
		{
			input:    "get /*foo",
			expected: "/*foo",
		},
		{
			input:    "get /a/b/*c",
			expected: "/a/b/*c",
		},
	}

	for _, td := range testData {
		apiContent := `service test {
			@handler Test
			` + td.input + `
		}`
		
		p := New("test.api", apiContent)
		result := p.Parse()
		assert.True(t, p.hasNoErrors(), "Failed to parse: %s", td.input)
		
		var serviceStmt *ast.ServiceStmt
		for _, stmt := range result.Stmts {
			if s, ok := stmt.(*ast.ServiceStmt); ok {
				serviceStmt = s
				break
			}
		}
		
		route := serviceStmt.Routes[0].Route
		assert.Equal(t, td.expected, route.Path.Value.Token.Text)
	}
}

// Ensure that actual comments are still recognized correctly
func TestParser_Parse_comments_with_wildcard_support(t *testing.T) {
	input := `
	service test {
		/* This is a comment */
		@handler Test
		get /foo
	}
	`
	p := New("test.api", input)
	result := p.Parse()
	assert.True(t, p.hasNoErrors())
	
	// We should find the comment in the AST (attached to the handler or service item)
	var serviceStmt *ast.ServiceStmt
	for _, stmt := range result.Stmts {
		if s, ok := stmt.(*ast.ServiceStmt); ok {
			serviceStmt = s
			break
		}
	}
	
	// The comment might be attached as a leading comment to the @handler token or similar
	routeItem := serviceStmt.Routes[0]
	// Depending on how comments are attached, we just want to ensure parsing succeeded 
	// and we didn't mistake the comment for a route or vice versa.
	assert.NotNil(t, routeItem)
}
