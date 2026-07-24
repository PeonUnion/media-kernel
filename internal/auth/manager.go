package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/peon-union/media-kernel/internal/log"
	"github.com/peon-union/media-kernel/internal/model"
	"github.com/peon-union/media-kernel/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	// SettingKeyJWTSecret 数据库中存储 JWT Secret 的键名。
	SettingKeyJWTSecret = "jwt_secret"
)

// Manager 认证管理器，负责管理员初始化、口令验证与 API Key 管理。
type Manager struct {
	userRepo  *repository.UserRepository
	keyRepo   *repository.APIKeyRepository
	settingRepo *repository.SettingRepository
	logger    log.Logger
}

// NewManager 创建认证管理器。
func NewManager(userRepo *repository.UserRepository, keyRepo *repository.APIKeyRepository, settingRepo *repository.SettingRepository, logger log.Logger) *Manager {
	return &Manager{
		userRepo:    userRepo,
		keyRepo:     keyRepo,
		settingRepo: settingRepo,
		logger:      logger,
	}
}

// InitializeAdmin 初始化管理员账户。
// 若数据库中尚无 admin 用户，则创建并生成随机密码打印至日志。
// 返回生成的随机密码明文（仅此一次暴露）。
func (m *Manager) InitializeAdmin() (string, error) {
	count, err := m.userRepo.Count()
	if err != nil {
		return "", fmt.Errorf("查询用户数量失败: %w", err)
	}

	if count > 0 {
		m.logger.Info("检测到已有用户记录，跳过 admin 初始化")
		return "", nil
	}

	// 生成 32 字符随机密码
	password, err := generateRandomPassword(32)
	if err != nil {
		return "", fmt.Errorf("生成随机密码失败: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("密码哈希失败: %w", err)
	}

	admin := &model.User{
		Username:     "admin",
		PasswordHash: string(hashedPassword),
		IsAdmin:      true,
	}

	if err := m.userRepo.Create(admin); err != nil {
		return "", fmt.Errorf("创建 admin 用户失败: %w", err)
	}

	m.logger.Warn("========================================")
	m.logger.Warn("管理员账户已初始化！")
	m.logger.Warn("用户名: admin")
	m.logger.Warn("密码: " + password)
	m.logger.Warn("请立即登录并修改密码！")
	m.logger.Warn("========================================")

	return password, nil
}

// Authenticate 验证用户名密码。
func (m *Manager) Authenticate(username, password string) (*model.User, error) {
	user, err := m.userRepo.FindByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("用户不存在或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("用户不存在或密码错误")
	}

	return user, nil
}

// GenerateAPIKey 为指定用户生成 API Key。
// 返回 API Key 明文（仅此一次返回）和其 SHA-256 哈希。
func (m *Manager) GenerateAPIKey(userID uint, description string) (string, error) {
	// 生成 48 字符随机 API Key
	apiKey, err := generateRandomPassword(48)
	if err != nil {
		return "", fmt.Errorf("生成 API Key 失败: %w", err)
	}

	keyHash := sha256Hex(apiKey)

	ak := &model.APIKey{
		KeyHash:     keyHash,
		Description: description,
		UserID:      userID,
	}

	if err := m.keyRepo.Create(ak); err != nil {
		return "", fmt.Errorf("保存 API Key 失败: %w", err)
	}

	m.logger.Info("已生成新的 API Key", log.Uint("key_id", ak.ID), log.String("description", description))

	return apiKey, nil
}

// ValidateAPIKey 验证 API Key 是否有效。
// 使用常量时间比较（ConstantTimeCompare）防止时序攻击。
func (m *Manager) ValidateAPIKey(apiKey string) (*model.APIKey, error) {
	keyHash := sha256Hex(apiKey)

	ak, err := m.keyRepo.FindByKeyHash(keyHash)
	if err != nil {
		return nil, fmt.Errorf("API Key 无效")
	}

	// 常量时间比较
	if !hmac.Equal([]byte(keyHash), []byte(ak.KeyHash)) {
		return nil, fmt.Errorf("API Key 无效")
	}

	// 更新最后使用时间（Go 层赋值，不依赖数据库 CURRENT_TIMESTAMP）
	now := time.Now().UTC()
	if err := m.keyRepo.UpdateLastUsedAt(ak.ID, now); err != nil {
		m.logger.Warn("更新 API Key 最后使用时间失败", log.Uint("key_id", ak.ID))
	}

	return ak, nil
}

// sha256Hex 计算 SHA-256 哈希并返回十六进制字符串。
func sha256Hex(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

// generateRandomPassword 生成指定长度的随机密码（可打印 ASCII 字符）。
func generateRandomPassword(length int) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()-_=+"
	result := make([]byte, length)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		result[i] = charset[n.Int64()]
	}
	return string(result), nil
}

// InitJWTSecret 获取或初始化 JWT Secret。
// 首次启动时自动生成 64 字符随机密钥并存入数据库，后续从数据库读取。
func (m *Manager) InitJWTSecret() (string, error) {
	secret, err := m.settingRepo.Get(SettingKeyJWTSecret)
	if err != nil {
		return "", fmt.Errorf("读取 JWT Secret 失败: %w", err)
	}
	if secret != "" {
		return secret, nil
	}

	// 生成 64 字符随机密钥
	secret, err = generateRandomPassword(64)
	if err != nil {
		return "", fmt.Errorf("生成 JWT Secret 失败: %w", err)
	}

	if err := m.settingRepo.Set(SettingKeyJWTSecret, secret); err != nil {
		return "", fmt.Errorf("保存 JWT Secret 失败: %w", err)
	}

	m.logger.Info("JWT Secret 已自动生成并保存到数据库")
	return secret, nil
}

// GetUser 根据用户 ID 查找用户。
func (m *Manager) GetUser(id uint) (*model.User, error) {
	return m.userRepo.FindByID(id)
}

// ChangePassword 修改用户密码。需验证旧密码正确。
func (m *Manager) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := m.userRepo.FindByID(userID)
	if err != nil {
		return fmt.Errorf("用户不存在")
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return fmt.Errorf("旧密码错误")
	}

	// 新密码加密
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	user.PasswordHash = string(hashed)
	if err := m.userRepo.Update(user); err != nil {
		return fmt.Errorf("保存新密码失败: %w", err)
	}

	m.logger.Info("用户密码已修改", log.Uint("user_id", userID))
	return nil
}

// ListAPIKeys 列出指定用户的所有 API Key。
func (m *Manager) ListAPIKeys(userID uint) ([]model.APIKey, error) {
	return m.keyRepo.FindByUserID(userID)
}

// Ensure JSON encoding is used
var _ = json.Marshal

// ---------- JWT 签发与验证 ----------

// JWTClaims JWT 载荷。
type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

// IssueToken 签发简化版 JWT（HMAC-SHA256）。
// 生产环境建议使用 github.com/golang-jwt/jwt/v5。
func IssueToken(userID uint, username string, isAdmin bool, secret string) (string, error) {
	header := `{"alg":"HS256","typ":"JWT"}`
	now := time.Now().Unix()
	payload := fmt.Sprintf(`{"user_id":%d,"username":"%s","is_admin":%v,"iat":%d}`,
		userID, username, isAdmin, now)

	enc := func(s string) string {
		return strings.TrimRight(base64URLEncode([]byte(s)), "=")
	}

	headerEnc := enc(header)
	payloadEnc := enc(payload)

	sigInput := headerEnc + "." + payloadEnc
	mac := hmacSHA256([]byte(sigInput), []byte(secret))
	sig := enc(string(mac))

	return headerEnc + "." + payloadEnc + "." + sig, nil
}

// ValidateToken 验证 JWT token 并返回 claims。
func ValidateToken(token string, secret string) (*JWTClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("token 格式无效")
	}

	// 验证签名
	sigInput := parts[0] + "." + parts[1]
	expectedMAC := hmacSHA256([]byte(sigInput), []byte(secret))
	expectedSig := strings.TrimRight(base64URLEncode([]byte(expectedMAC)), "=")

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, fmt.Errorf("token 签名无效")
	}

	// 解析 payload
	payloadBytes, err := base64URLDecode(parts[1])
	if err != nil {
		return nil, fmt.Errorf("token 载荷解析失败: %w", err)
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("token 载荷解码失败: %w", err)
	}

	return &claims, nil
}

func base64URLEncode(data []byte) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	encoded = strings.ReplaceAll(encoded, "+", "-")
	encoded = strings.ReplaceAll(encoded, "/", "_")
	return encoded
}

func base64URLDecode(s string) ([]byte, error) {
	// 补全 = 填充
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	s = strings.ReplaceAll(s, "-", "+")
	s = strings.ReplaceAll(s, "_", "/")
	return base64.StdEncoding.DecodeString(s)
}

func hmacSHA256(data, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return string(mac.Sum(nil))
}

// 确保 import 被使用
var _ = strings.TrimSpace
