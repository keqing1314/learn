package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// gin是一个高效且强大的go web服务开发框架
// 创建一个后端服务很简单，这样就行了
// 我这里写的稍微有点复杂，但是这样的结构很清晰
// 封装了app，简化main初始化
// 请求经过路由器转发到对应的handler处理器，再经由handler调用对应的service
// 再一层一层的返回去，就是典型的分层结构

var srvCloseErr = http.ErrServerClosed

func main() {

	// 就是localhost:8081
	app := NewApp(":8081")
	srv := app.Srv

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, srvCloseErr) {
			log.Fatalf("服务启动失败%v", err)
		}
	}()
	fmt.Println("服务启动成功!")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("收到关闭指令，正在关闭服务中...")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("关闭服务出现问题，强制关闭!")
	}
	fmt.Println("服务关闭成功 Bye!")
}

// ========= App =========
// 这里为了方便将App，Router，Handler， Service写在main包中的
// 如果学习过java或者其他后端语言，并且写过实际项目，我们肯定是将这些放在自己的包中
// App一般定义在di包中，直接将所需要的依赖全部注入进来，在main中直接引入就行了
// di就是依赖注入，go中推崇简单的方式，可自己单独抽离一个包来手动写依赖注入
// 也可以使用wire这种简单框架，其他的我个人不推荐

type App struct {
	Srv *http.Server
}

func NewApp(addr string) *App {
	srv := NewService()
	handler := NewHandler(srv)
	router := NewRouter(handler)
	// router.MaxMultipartMemory = 1 << 20

	return &App{
		Srv: &http.Server{
			Handler: router,
			Addr:    addr,
		},
	}
}

// ========== 响应 ==========
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func Ok(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "success!",
		Data: data,
	})
}

func OkXML(ctx *gin.Context, data any) {
	ctx.XML(http.StatusOK, data)
}

func OkYAML(ctx *gin.Context, data any) {
	ctx.YAML(http.StatusOK, data)
}

func OkProtoBuf(ctx *gin.Context, data any) {
	ctx.ProtoBuf(http.StatusOK, data)
}

func Fail(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, Response{
		Code: -1,
		Msg:  "failed!",
		Data: nil,
	})
}

// ========== 处理 ==========
type Handler struct {
	Serv Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{
		Serv: *serv,
	}
}

func (h *Handler) handler(c *gin.Context) {
	Ok(c, h.Serv.GetName())
}

func (h *Handler) params(c *gin.Context) {
	// 路径参数获取方式
	name := c.Param("name")
	Ok(c, "你好 "+name)
}

func (h *Handler) query(c *gin.Context) {
	// 查询参数获取方式
	key := c.Query("key")
	Ok(c, fmt.Sprintf("你查询的关键词%s不存在", key))
}

func (h *Handler) form(c *gin.Context) {
	// 表单结果
	name := c.PostForm("name")
	age := c.PostForm("age")
	Ok(c, fmt.Sprintf("收到表单负载: name=%v, age=%v", name, age))
}

func (h *Handler) queryAndForm(c *gin.Context) {
	page := c.Query("page")
	size := c.Query("size")
	name := c.PostForm("name")
	age := c.PostForm("age")

	Ok(c, fmt.Sprintf("查询和表单: page=%v,size=%v,name=%v,age=%v", page, size, name, age))
}

func (h *Handler) queryAndFormMap(c *gin.Context) {
	ids := c.QueryMap("ids")
	names := c.PostFormMap("names")

	Ok(c, fmt.Sprintf("Map查询和表单: ids=%v,names=%v", ids, names))
}

func (h *Handler) upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("上传错误:%v\n", err)
		Fail(c)
		return
	}
	fmt.Println(file.Filename) // 文件名

	dst := filepath.Join("./files/", filepath.Base(file.Filename))
	c.SaveUploadedFile(file, dst)
	Ok(c, "文件上传成功")
}

func (h *Handler) uploadLimitSize(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)

	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		if _, ok := err.(*http.MaxBytesError); ok {
			log.Println("文件过大，限制为1M")
		}
		Fail(c)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		log.Println(err)
		Fail(c)
		return
	}
	fmt.Println("文件名", file.Filename)
	// 这是目标地址
	dst := filepath.Join("./files", filepath.Base(file.Filename))
	c.SaveUploadedFile(file, dst)
	Ok(c, "文件上传成功")
}

func (h *Handler) multiUpload(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		log.Println(err)
		Fail(c)
		return
	}

	files := form.File["files"]

	for _, file := range files {
		fmt.Println(file.Filename)
		dst := filepath.Join("./files", filepath.Base(file.Filename))
		c.SaveUploadedFile(file, dst)
	}

	Ok(c, "文件上传成功")
}

func (h *Handler) redirect(c *gin.Context) {
	log.Println("原神启动")
	c.Redirect(http.StatusMovedPermanently, "https://www.yuanshen.com/#/")
}

type LoginInfo struct {
	Username string `json:"username" form:"username" uri:"username"`
	Password string `json:"password" form:"password" uri:"password"`
}

func (h *Handler) login(c *gin.Context) {
	// 数据绑定，gin中提供两种绑定方式ShouldBind和Bind
	// 官方的建议使用使用ShouldBind可以更好的处理错误
	var loginInfo LoginInfo
	if err := c.ShouldBind(&loginInfo); err != nil {
		Fail(c)
		log.Println("数据绑定失败")
		return
	}
	fmt.Println("数据绑定负载", loginInfo)
	Ok(c, loginInfo)
}

type SearchRequest struct {
	Keyword string `json:"keyword" form:"keyword,default=默认条件"`
	Current int    `json:"current" form:"current,default=1"`
	Size    int    `json:"size" form:"size,default=10"`
}

func (h *Handler) getInfo(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Println("查询参数绑定失败", err.Error())
		Fail(c)
		return
	}

	fmt.Println("查询参数负载", req)
	Ok(c, req)
}

func (h *Handler) getInfo1(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBind(&req); err != nil {
		log.Println("查询参数绑定失败", err.Error())
		Fail(c)
		return
	}

	fmt.Println("查询参数负载", req)
	Ok(c, req)
}

func (h *Handler) login1(c *gin.Context) {
	var loginInfo LoginInfo
	if err := c.ShouldBindUri(&loginInfo); err != nil {
		log.Println(err.Error())
		Fail(c)
		return
	}
	fmt.Println("绑定uri", loginInfo)
	Ok(c, loginInfo)
}

type authHeader struct {
	Token string `header:"Auth"`
}

func (h *Handler) parseHeader(c *gin.Context) {
	var header authHeader
	if err := c.ShouldBindHeader(&header); err != nil {
		log.Println(err.Error())
		Fail(c)
		return
	}
	Ok(c, header.Token)
}

type User struct {
	Username string `json:"username" xml:"username" yaml:"username"`
	Email    string `json:"email" xml:"email" yaml:"email"`
	Addr     string `json:"address" xml:"address" yaml:"address"`
}

func (h *Handler) getUser(c *gin.Context) {
	var users []User
	for i := range 3 {
		username := "User" + strconv.Itoa(i)
		email := username + "@epnc.com"
		addr := "斜角诊所" + strconv.Itoa(i+1) + "号楼"

		users = append(users, User{
			Username: username,
			Email:    email,
			Addr:     addr,
		})
	}
	Ok(c, users)
}

func (h *Handler) getUserXml(c *gin.Context) {
	var users []User
	for i := range 3 {
		username := "User" + strconv.Itoa(i)
		email := username + "@epnc.com"
		addr := "斜角诊所" + strconv.Itoa(i+1) + "号楼"

		users = append(users, User{
			Username: username,
			Email:    email,
			Addr:     addr,
		})
	}
	OkXML(c, users)
}

func (h *Handler) getUserYaml(c *gin.Context) {
	var users []User
	for i := range 3 {
		username := "User" + strconv.Itoa(i)
		email := username + "@epnc.com"
		addr := "斜角诊所" + strconv.Itoa(i+1) + "号楼"

		users = append(users, User{
			Username: username,
			Email:    email,
			Addr:     addr,
		})
	}
	OkYAML(c, users)
}

func (h *Handler) getUserProtoBuf(c *gin.Context) {

	user := User{
		Username: "法索",
		Email:    "fafa@epnc.com",
		Addr:     "斜角诊所",
	}

	OkProtoBuf(c, &user)
}

// =========== 服务 ===========
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetName() string {
	return "刻晴"
}

// =========== 路由 ===========
func NewRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode) // 设置模式
	engine := gin.Default()

	// 创建组
	api := engine.Group("/api")
	{
		api.GET("/getName", h.handler)
		// gin中提供多种HTTO方法
		// 例如GET POST PUT DELET PATCH OPTIONS HEAD
		// 但是公司的开发要求只能使用GET和POST，一般开发规范都是这样

		// 路径参数, 再handler中使用ctx.Parma(路径)
		api.GET("/get/:name", h.params)

		// 查询参数，就是经典的 前缀?key=""&name=""
		api.GET("/get", h.query)

		// 表单参数，
		api.POST("/save", h.form)

		// 查询参数和表单参数
		api.POST("/save1", h.queryAndForm)

		// map作为查询参数和表单参数
		api.POST("/save2", h.queryAndFormMap)

		// 单文件上传
		api.POST("/upload", h.upload)

		// 单文件上传-限制大小
		api.POST("/upload1", h.uploadLimitSize)

		// 多文件上传
		api.POST("/uploads", h.multiUpload)

		// 重定向
		api.GET("/yuanshen", h.redirect)
	}

	// 数据绑定分组
	bind := engine.Group("/bind")
	{
		bind.POST("/login", h.login)

		// 仅仅绑定查询参数
		bind.POST("/get", h.getInfo)

		// 绑定查询参数或者form参数
		// shouldBind会根据请求方式的不同自动适配
		// get请求直接使用查询参数绑定
		// post请求会根据cotent-type的类型来适配json绑定，xml绑定等
		bind.GET("/get1", h.getInfo1)
		bind.POST("/get1", h.getInfo1)

		// 绑定uri
		bind.POST("/:username/:password", h.login1)

		// 绑定hander
		bind.POST("/header", h.parseHeader)
	}

	// 渲染
	// gin中支持多种渲染格式，json，xml，yaml，toml，protobuf
	render := engine.Group("/render")
	{
		// 渲染json结果
		render.GET("/getUser", h.getUser)

		// 渲染xml结果
		render.GET("/getUserXml", h.getUserXml)

		// 渲染yaml结果
		render.GET("/getUserYaml", h.getUserYaml)

		// 渲染protoBuf结果
		// 这个不是这样处理的，有点复杂，不能这样写
		render.GET("/getUserProtoBuf", h.getUserProtoBuf)

		// SecureJSON
		// 这个提一嘴，这个再老旧浏览器中可以解决json劫持的问题
		// 但是现在的浏览器已经将这个问题给解决了
	}

	// 中间件
	// gin中可以自定义中间件，例如限制并发请求速率，日志记录，权限验证等中间件
	middleware := engine.Group("/middle")
	middleware.Use(func(ctx *gin.Context) {
		log.Println("请求ip", ctx.ClientIP())
		log.Println("之前的打印")
		ctx.Next()
		// 如果Next代指的逻辑出现panic
		// 后面的逻辑就不会执行
		log.Println("之后的打印")
	})
	middleware.Use(ConcurrencyLimit(10))
	{
		middleware.GET("/get", func(ctx *gin.Context) {
			log.Println("逻辑执行")
			// panic("测试panic对中间件的影响")
			ctx.String(http.StatusOK, "测试自定义中间件")
		})
	}

	return engine
}

func ConcurrencyLimit(max int) gin.HandlerFunc {
	limitStream := make(chan struct{}, max)

	return func(ctx *gin.Context) {
		select {
		case limitStream <- struct{}{}:
		default:
			ctx.JSON(http.StatusTooManyRequests, gin.H{
				"message": "请求过多，请稍后重试",
			})
			return
		}

		defer func() {
			<-limitStream
		}()

		ctx.Next()
	}
}
