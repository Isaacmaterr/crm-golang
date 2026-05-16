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

// @Summary      Criar usuário
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.UserCreated true "Dados do usuário"
// @Success      200 {object} map[string]interface{}
// @Failure      422 {object} map[string]interface{}
// @Router       /logado/user/created [post]
func (userController *UserController) CreateUser(ctx *gin.Context) {
	var validation validations.UserCreated
	err := ctx.ShouldBindJSON(&validation)
	if err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"ok":     false,
			"error":  err.Error(),
			"status": "failed"})
		return
	}
	var user models.User
	user.Nick = validation.Nick
	user.Username = validation.Username
	user.Password = validation.Password
	hashpassword, _ := HashPassword(user.Password)
	user.Password = hashpassword

	id, err := userController.UserRepo.Insert(user)

	if err != nil {
		log.Println(err.Error())
	}

	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"id":     id,
		"status": "success",
	})
}

// @Summary      Listar usuários
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body validations.UserList true "Paginação"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/user/list [post]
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
		err := rows.Scan(&user.ID, &user.Nick, &user.Activated)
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

// @Summary      Buscar usuário por ID
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuário"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/user/get/{id} [get]
func (userController *UserController) GetUser(ctx *gin.Context) {
	userIdParam := ctx.Param("id")
	userId, _ := strconv.Atoi(userIdParam)
	row := userController.UserRepo.SearchUserById(userId)
	var user models.User
	row.Scan(&user.ID, &user.Username, &user.Nick, &user.Activated)
	ctx.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

// @Summary      Atualizar usuário
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "ID do usuário"
// @Param        body body validations.UserUpdated true "Dados para atualização"
// @Success      200 {object} map[string]interface{}
// @Router       /logado/user/updated/{id} [post]
func (userController *UserController) UpdateUser(ctx *gin.Context) {
	var validation validations.UserUpdated
	userIdParam := ctx.Param("id")
	userId, _ := strconv.Atoi(userIdParam)
	ctx.ShouldBindJSON(&validation)
	log.Println(validation)
	err := userController.UserRepo.UpdateUserNickAndActive(userId, validation.Nick, validation.Activated)
	if err != nil {

		userController.logger.Error(err.Error())
	}
	ctx.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"status": "success",
	})
}

// @Summary      Login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body models.User true "Credenciais"
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{}
// @Router       /login [post]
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
		"code":  http.StatusOK,
		"token": token,
	})
}
