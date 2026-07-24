package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
)

// NewToolResultText 创建一个文本类型的工具调用结果。
func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent(text),
		},
	}
}

// NewToolResultError 创建一个错误类型的工具调用结果。
func NewToolResultError(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent(text),
		},
		IsError: true,
	}
}
