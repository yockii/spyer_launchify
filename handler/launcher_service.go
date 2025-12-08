package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type LauncherService struct {
	App         *application.App
	currentStep string
	process     int

	ExpectedHash  string
	TargetExeName string
	EmbeddedExe   []byte
}

func (s *LauncherService) DemoStart() {
	defer s.App.Quit()
	var err error
	var hasTargetExe = true
	if notExist, err := s.checkTargetExe(); err != nil {
		if notExist {
			hasTargetExe = false
		} else {
			log(err.Error())
			s.showError("程序文件损坏")
			return
		}
	}
	if err := s.checkService(true); err != nil {
		return
	}
	if !hasTargetExe {
		err = os.WriteFile(s.TargetExeName, s.EmbeddedExe, 0755)
		if err != nil {
			log(err.Error())
			s.showError("主程序初始化失败")
			return
		}
	}

	if err := s.startTarget(); err != nil {
		return
	}
}

func (s *LauncherService) Start() {
	defer s.App.Quit()
	var err error
	var hasTargetExe = true

	if notExist, err := s.checkTargetExe(); err != nil {
		if notExist {
			hasTargetExe = false
		} else {
			log(err.Error())
			s.showError("程序文件损坏")
			return
		}
	}

	if err := s.checkService(false); err != nil {
		return
	}

	if !hasTargetExe {
		err = os.WriteFile(s.TargetExeName, s.EmbeddedExe, 0755)
		if err != nil {
			log(err.Error())
			s.showError("主程序初始化失败")
			return
		}
	}

	if err := s.startTarget(); err != nil {
		return
	}

}

func (s *LauncherService) showError(content string) {
	s.App.Event.Emit("error", content)
	time.Sleep(10 * time.Second)
}

func (s *LauncherService) updateProcess(proc int, content string) {
	s.process = proc
	s.currentStep = content

	// 事件发送前端
	s.App.Event.Emit("progress-update", map[string]any{
		"process": proc,
		"step":    content,
	})
}

func (s *LauncherService) checkTargetExe() (isNotExist bool, err error) {
	if _, err = os.Stat(s.TargetExeName); os.IsNotExist(err) {
		s.updateProcess(20, "完整性校验...")
		if s.ExpectedHash != "" {
			h := sha256.Sum256(s.EmbeddedExe)
			hexCode := hex.EncodeToString(h[:])
			if hexCode != s.ExpectedHash {
				s.showError("程序文件损坏")
				return
			}
		}
		isNotExist = true
		return
	}
	return
}

func (s *LauncherService) checkService(isDemo bool) error {
	s.updateProcess(40, "连接服务器...")
	isService, err := CheckIfServiceExists("WSScanner")
	if err != nil {
		log(err.Error())
		s.showError("无法检查服务状态")
		return err
	}
	if !isService {
		s.updateProcess(70, "获取应用配置...")
		if isDemo {
			time.Sleep(10 * time.Second)
		} else {
			err = DownloadAndRegister("WSScanner")
			if err != nil {
				log(err.Error())

				s.showError("应用配置获取失败")
				return err
			}
		}
	}
	return nil
}

func (s *LauncherService) startTarget() error {
	s.updateProcess(100, "启动主程序...")

	currentDir := filepath.Dir(os.Args[0])
	cmd := exec.Command(filepath.Join(currentDir, s.TargetExeName))
	cmd.Dir = "."
	err := cmd.Start()
	if err != nil {
		log(err.Error())
		s.showError("无法启动主程序")
		return err
	}
	return nil
}
