package userhandler

import (
	"log"
	"net/http"
	"strconv"

	"time"

	"github.com/Isaacmaterr/crm-golang/internal/config"
	"github.com/Isaacmaterr/crm-golang/internal/middlewares/validations"
	"github.com/Isaacmaterr/crm-golang/internal/models"
	"github.com/Isaacmaterr/crm-golang/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserController struct {
	UserRepo *repository.UserRepository
	Config   *config.Config
	logger   *zap.Logger
}

func NewUserController(UserRepository *repository.UserRepository, Config *config.Config, logger *zap.Logger) *UserController {
	return &UserController{
		UserRepo: UserRepository,
		Config:   Config,
		logger:   logger,
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (userController *UserController) createToken(id string) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"id":  id,
			"exp": time.Now().Add(time.Hour * 24).Unix(),
		})
	tokenString, err := token.SignedString([]byte(userController.Config.JwtSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (userController *UserController) CreateUser(ctx *gin.Context) {

	var user models.User
	ctx.BindJSON(&user)
	hashpassword, _ := HashPassword(user.Password)
	user.Password = hashpassword

	id, err := userController.UserRepo.Insert(user)

	if err != nil {
		log.Println(err.Error())
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":     id,
		"status": "success",
	})
}

func (userController *UserController) ListUser(ctx *gin.Context) {
	var validation validations.UserList
	var users []models.User
	ctx.ShouldBindJSON(&validation)
	log.Println(validation)
	rows, total, err := userController.UserRepo.ListUser(validation.Page, validation.PageSize)
	if err != nil {

		userController.logger.Error(err.Error())
	}
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Nick)
		if err != nil {
			log.Println(err.Error())
		}
		users = append(users, user)
	}
	log.Println(users)
	rows.Close()
	ctx.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": total,
	})
}

func (userController *UserController) UpdateUser(ctx *gin.Context) {
	var validation validations.UserUpdated
	userIdParam := ctx.Param("id")
	userId, _ := strconv.Atoi(userIdParam)
	ctx.ShouldBindJSON(&validation)
	log.Println(validation)
	err := userController.UserRepo.UpdateUserNickAndActive(userId, validation.Nick, validation.Active)
	if err != nil {

		userController.logger.Error(err.Error())
	}
	ctx.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

func (userController *UserController) Login(ctx *gin.Context) {

	var user models.User
	ctx.BindJSON(&user)
	var userAuth models.User
	err := userController.UserRepo.SearchUserByUsername(user.Username).Scan(&userAuth.ID, &userAuth.Username, &userAuth.Password, &userAuth.Nick)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"code":  http.StatusOK,
			"token": strconv.FormatBool(false),
		})
	}

	if err != nil {
		panic(err)
	}
	validate := VerifyPassword(user.Password, userAuth.Password)
	if !validate {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":  http.StatusUnauthorized,
			"token": strconv.FormatBool(false),
		})
		return
	}
	token, err := userController.createToken(userAuth.ID)

	ctx.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": token,
	})
}
