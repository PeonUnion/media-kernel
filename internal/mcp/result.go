package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
)

// NewToolResultText 创建一个文本类型的工具调用结果。
// mcp-go v0.5.0 未提供此辅助函数，此处手动实现。
func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []interface{}{
			mcp.NewTextContent(text),
		},
	}
}

// NewToolResultError 创建一个错误类型的工具调用结果。
func NewToolResultError(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []interface{}{
			mcp.NewTextContent(text),
		},
		IsError: true,
	}
}
