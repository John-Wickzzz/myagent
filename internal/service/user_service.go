package service

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"myagent/internal/model"
)

// UserService 用户服务
type UserService struct {
	db *gorm.DB
}

// NewUserService 构造函数
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// RegisterRequest 注册请求参数
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=32"`
}

// Register 执行注册逻辑
func (s *UserService) Register(req *RegisterRequest) (*model.User, error) {
	// 1. 检查用户名是否已存在
	var existing model.User
	result := s.db.Where("username = ? AND deleted_at IS NULL", req.Username).First(&existing)
	if result.Error == nil {
		return nil, errors.New("用户名已存在")
	}

	// 2. 密码加密 (bcrypt)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	// 3. 创建用户记录
	user := model.User{
		Username: req.Username,
		Password: string(hashedPassword), // 存加密后的密码
	}

	// 4. 写入数据库
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	// 5. 返回用户信息（密码字段会被 json:"-" 自动忽略）
	return &user, nil
}

// LoginRequest 登录请求参数
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 执行登录逻辑（返回 token，阶段 1 先返回简单字符串）
func (s *UserService) Login(req *LoginRequest) (string, error) {
	// 1. 查询用户
	var user model.User
	result := s.db.Where("username = ? AND deleted_at IS NULL", req.Username).First(&user)
	if result.Error != nil {
		return "", errors.New("用户名或密码错误")
	}

	// 2. 验证密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return "", errors.New("用户名或密码错误")
	}

	// 3. 生成简单 Token（阶段 1：时间戳+用户名，生产环境请用 JWT）
	token := fmt.Sprintf("token_%s_%d", user.Username, time.Now().Unix())
	return token, nil
}

// ExtractUserIDFromToken 从Token中提取用户ID（简化版）
func ExtractUserIDFromToken(token string) (uint, error) {
	// 阶段1：简化处理，直接返回默认用户ID 1
	// 实际应用中应该解析Token并验证，然后返回对应的用户ID
	return 1, nil
}
