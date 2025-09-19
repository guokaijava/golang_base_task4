package dbutil

import (
	"fmt"
	"github.com/spf13/viper"
	"golang_base_task4/config"
	"golang_base_task4/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func InitDB() config.Config {
	var conf config.Config
	viper.SetConfigFile("etc/config.yml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatal("读取配置失败:", err)
	}
	if err := viper.Unmarshal(&conf); err != nil {
		log.Fatal("解析配置失败:", err)
	}
	var err error
	// 初始化数据库
	dsn := conf.Database.Dsn
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	// 自动迁移
	err = DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
	if err != nil {
		return config.Config{}
	}
	fmt.Println("数据库连接成功")
	return conf
}
