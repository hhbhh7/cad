// seeder 把 CHD 数据集批量导入到数据库中，作为演示种子数据。
//
// 典型用法：
//
//	go run ./cmd/seeder -src "D:\code\bishe\CHD数据模型\CHD数据模型\code" -count 50
//
// 只导入到 status=1（资料已完善）状态：筛查记录已创建但还未提交算法分析，
// 演示时可以现场点"提交分析"让算法跑，保持真实使用体验。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"cad-screening/internal/config"
	"cad-screening/internal/db"
	"cad-screening/internal/seed"

	"gorm.io/gorm/logger"
)

func main() {
	var (
		src        string
		count      int
		withImages bool
		reset      bool
		dryRun     bool
	)

	flag.StringVar(&src, "src", "", "CHD 数据集 code 目录路径（包含 datasets/ 与 data/）")
	flag.IntVar(&count, "count", 50, "最多导入的患者数量，<=0 表示全部")
	flag.BoolVar(&withImages, "with-images", true, "是否复制眼底图像到 uploads/seed/")
	flag.BoolVar(&reset, "reset", false, "导入前清空已有种子数据（按 patient_no 前缀 SEED- 识别）")
	flag.BoolVar(&dryRun, "dry-run", false, "只解析不写库，用于验证数据格式")
	flag.Parse()

	if src == "" {
		// 自动检测项目目录结构下的默认位置
		src = autoDetectSource()
		if src == "" {
			log.Fatalf("请通过 -src 指定 CHD 数据集 code 目录")
		}
		log.Printf("自动定位数据集: %s", src)
	}

	// 校验关键子目录
	for _, sub := range []string{"datasets/dataset_all", "datasets/train.txt", "datasets/test.txt", "data"} {
		p := filepath.Join(src, sub)
		if _, err := os.Stat(p); err != nil {
			log.Fatalf("数据集目录不完整，找不到: %s", p)
		}
	}

	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	gormDB, err := db.New(&cfg.Database, logger.Warn)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	log.Printf("数据库连接成功: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	opt := seed.ImportOptions{
		SourceDir:  src,
		UploadDir:  cfg.Upload.Dir,
		MaxCount:   count,
		WithImages: withImages,
		Reset:      reset,
		DryRun:     dryRun,
	}

	result, err := seed.ImportCHDDataset(gormDB, opt)
	if err != nil {
		log.Fatalf("导入失败: %v", err)
	}

	fmt.Println()
	fmt.Println("═══════════════ 导入完成 ═══════════════")
	fmt.Printf("  患者: %d  筛查: %d  图像: %d\n",
		result.Patients, result.Screenings, result.Images)
	fmt.Printf("  跳过: %d  失败: %d  耗时: %s\n",
		result.Skipped, result.Failed, result.Elapsed)
	if dryRun {
		fmt.Println("  [dry-run 模式，实际未写入数据库]")
	}
	fmt.Println("══════════════════════════════════════════")
}

// autoDetectSource 尝试在仓库父级目录里找 CHD 数据集。
// 优先级：./../CHD*/code → ./../CHD*/CHD*/code
func autoDetectSource() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	// 向上找到项目根目录
	roots := []string{cwd, filepath.Dir(cwd), filepath.Dir(filepath.Dir(cwd))}
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || len(e.Name()) < 3 {
				continue
			}
			if e.Name()[:3] != "CHD" {
				continue
			}
			// 先试外层直接是 code
			candidate := filepath.Join(root, e.Name(), "code")
			if _, err := os.Stat(filepath.Join(candidate, "datasets")); err == nil {
				return candidate
			}
			// 再试双层嵌套 CHD*/CHD*/code
			inner, _ := os.ReadDir(filepath.Join(root, e.Name()))
			for _, ie := range inner {
				if ie.IsDir() && len(ie.Name()) >= 3 && ie.Name()[:3] == "CHD" {
					c2 := filepath.Join(root, e.Name(), ie.Name(), "code")
					if _, err := os.Stat(filepath.Join(c2, "datasets")); err == nil {
						return c2
					}
				}
			}
		}
	}
	return ""
}
