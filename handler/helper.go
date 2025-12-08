package handler

import (
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

func log(content string) {
	// slog.Info(content)
}

func CheckIfServiceExists(serviceName string) (bool, error) {
	m, err := mgr.Connect()
	if err != nil {
		return false, err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		if errno, ok := err.(syscall.Errno); ok {
			if errno == windows.ERROR_SERVICE_DOES_NOT_EXIST {
				return false, nil
			}
		}

		return false, err
	}
	defer s.Close()

	config, err := s.Config()
	if err != nil {
		return false, err
	}

	if config.StartType != windows.SERVICE_AUTO_START {
		config.StartType = windows.SERVICE_AUTO_START
		err = s.UpdateConfig(config)
		if err != nil {
			return false, err
		}
	}

	// 检查服务是否启动
	status, err := s.Query()
	if err != nil {
		return false, err
	}
	if status.State != windows.SERVICE_RUNNING {
		// 未启动状态
		s.Start()
	}

	// // 打开服务控制管理器（SCM）
	// scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	// if err != nil {
	// 	return false, err
	// }
	// defer windows.CloseServiceHandle(scm)

	// // 尝试打开指定服务（仅需查询权限）
	// h, err := windows.OpenService(scm, syscall.StringToUTF16Ptr(serviceName), windows.SERVICE_QUERY_STATUS)
	// if err != nil {
	// 	if err == windows.ERROR_SERVICE_DOES_NOT_EXIST {
	// 		return false, nil
	// 	}
	// 	return false, err
	// }
	// defer windows.CloseServiceHandle(h)

	return true, nil
}
