package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"math/rand"
	"time"
)

// TestData 测试表结构体
type TestData struct {
	gorm.Model
	Content string `gorm:"size:255;comment:测试内容"`
}

// 数据库配置（完全匹配你的 MySQL Router）
const (
	// 读写端口列表（主库）
	writeDSNFormat = "root:123456@tcp(127.0.0.1:%s)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	writePorts     = "6444,6446,6448"

	// 只读端口列表（从库）
	readDSNFormat = "root:123456@tcp(127.0.0.1:%s)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	readPorts     = "6445,6447,6449"
)

// 全局DB对象（支持读写分离）
var db *gorm.DB

func main() {
	// 1. 初始化数据库连接（读写分离）
	initDB()

	// 2. 自动创建表
	err := db.AutoMigrate(&TestData{})
	if err != nil {
		panic("自动建表失败：" + err.Error())
	}
	fmt.Println("✅ 数据库连接成功，表初始化完成")

	// 3. 启动定时任务：每秒写10条 + 读1次
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	fmt.Println("✅ 开始执行读写任务（每秒写10条，读1次）...")
	for range ticker.C {
		doWriteTask(5) // 写10条
		doReadTask()   // 读1次
		doCountTask()  // 统计数据总条数
	}
}

// initDB 初始化读写分离数据库
func initDB() {
	// 配置GORM日志（显示执行的SQL）
	gormLogger := logger.Default.LogMode(logger.Info)

	// 首先尝试在主库上创建数据库
	createDatabaseOnMaster()

	// 主库（写）连接
	writeDB := getRandomDBConn(writeDSNFormat, []string{"6444", "6446", "6448"})
	// 从库（读）连接
	readDB := getRandomDBConn(readDSNFormat, []string{"6445", "6447", "6449"})

	// 使用GORM内置读写分离
	db, _ = gorm.Open(mysql.New(mysql.Config{
		Conn: writeDB.ConnPool, // 默认写连接
	}), &gorm.Config{
		Logger: gormLogger,
	})

	// 绑定读写分离
	_ = db.Use(&gormPlugin{
		readDB: readDB,
	})
}

// createDatabaseOnMaster 在主库上创建数据库
func createDatabaseOnMaster() {
	// 主库端口列表
	masterPorts := []string{"6444", "6446", "6448"}

	// 尝试在每个主库端口上创建数据库
	for _, port := range masterPorts {
		// 连接到mysql默认数据库
		defaultDSN := fmt.Sprintf("root:123456@tcp(127.0.0.1:%s)/mysql?charset=utf8mb4&parseTime=True&loc=Local", port)
		defaultDB, err := gorm.Open(mysql.Open(defaultDSN), &gorm.Config{})
		if err != nil {
			fmt.Printf("⚠️  连接端口 %s 失败：%v\n", port, err)
			continue
		}

		// 尝试创建数据库
		createDB := "CREATE DATABASE IF NOT EXISTS testdb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
		if err := defaultDB.Exec(createDB).Error; err != nil {
			// 关闭连接
			if sqlDB, err := defaultDB.DB(); err == nil {
				sqlDB.Close()
			}
			fmt.Printf("⚠️  在端口 %s 创建数据库失败：%v\n", port, err)
			continue
		}

		// 关闭连接
		if sqlDB, err := defaultDB.DB(); err == nil {
			sqlDB.Close()
		}

		fmt.Printf("✅ 成功在端口 %s 创建数据库 testdb\n", port)
		return // 成功创建，退出循环
	}

	// 如果所有主库都失败，抛出错误
	panic("无法在任何主库上创建数据库 testdb")
}

// getRandomDBConn 随机获取一个数据库连接（实现Router负载均衡）
func getRandomDBConn(dsnFormat string, ports []string) *gorm.DB {
	// 随机选择一个Router端口
	rand.Seed(time.Now().UnixNano())
	port := ports[rand.Intn(len(ports))]
	dsn := fmt.Sprintf(dsnFormat, port)

	// 创建连接
	dbConn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败：" + err.Error())
	}

	// 设置连接池
	sqlDB, _ := dbConn.DB()
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)

	fmt.Printf("✅ 成功连接 MySQL Router 端口：%s\n", port)
	return dbConn
}

// doWriteTask 写入N条数据
func doWriteTask(count int) {
	for i := 0; i < count; i++ {
		data := TestData{
			Content: fmt.Sprintf("测试数据_%d_%d", time.Now().Unix(), i),
		}
		// 写操作：自动走 6444/6446/6447 读写端口
		if err := db.Create(&data).Error; err != nil {
			fmt.Printf("❌ 写入失败：%v\n", err)
		}
	}
	fmt.Printf("✅ 成功写入 %d 条数据\n", count)
}

// doCountTask 读取表中数据总条数
func doCountTask() {
	var count int64
	// 读操作：自动走 6445/6447/6449 只读端口
	if err := db.Model(&TestData{}).Count(&count).Error; err != nil {
		fmt.Printf("❌ 统计失败：%v\n", err)
		return
	}
	fmt.Printf("✅ 数据总条数：%d\n", count)
}

// doReadTask 读取最新1条数据
func doReadTask() {
	var data TestData
	// 读操作：自动走 6445/6447/6448 只读端口
	if err := db.Last(&data).Error; err != nil {
		fmt.Printf("❌ 读取失败：%v\n", err)
		return
	}
	fmt.Printf("✅ 读取成功：ID=%d, Content=%s\n", data.ID, data.Content)
}

// gormPlugin GORM读写分离插件
type gormPlugin struct {
	readDB *gorm.DB
}

func (g *gormPlugin) Name() string {
	return "rw-splitting"
}

func (g *gormPlugin) Initialize(db *gorm.DB) error {
	// 注册查询回调
	db.Callback().Query().Before("gorm:query").Register("rw-splitting:query", func(db *gorm.DB) {
		if g.readDB != nil {
			db.Statement.ConnPool = g.readDB.ConnPool
		}
	})
	return nil
}
