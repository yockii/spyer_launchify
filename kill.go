package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

func limitAndKill(imageName string) error {
	// 创建 Job Object
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(job)

	// 设置基本限制：不允许创建新进程，CPU 限制等
	var limit windows.JOBOBJECT_BASIC_LIMIT_INFORMATION
	limit.LimitFlags = windows.JOB_OBJECT_LIMIT_PRIORITY_CLASS | windows.JOB_OBJECT_LIMIT_JOB_MEMORY
	limit.PriorityClass = windows.IDLE_PRIORITY_CLASS

	_, err = windows.SetInformationJobObject(job, windows.JobObjectBasicLimitInformation, uintptr(unsafe.Pointer(&limit)), uint32(unsafe.Sizeof(limit)))
	if err != nil {
		return err
	}

	// 枚举所有 进程并加入 Job
	snapshot, _ := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	defer windows.CloseHandle(snapshot)

	var pe32 windows.ProcessEntry32
	pe32.Size = uint32(unsafe.Sizeof(pe32))
	windows.Process32First(snapshot, &pe32)

	for {
		if windows.UTF16ToString(pe32.ExeFile[:]) == imageName {
			hProc, _ := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, pe32.ProcessID)
			if hProc != 0 {
				windows.AssignProcessToJobObject(job, hProc)
				windows.CloseHandle(hProc)
				fmt.Printf("已将 PID=%d 加入限制 Job\n", pe32.ProcessID)
			}
		}
		if windows.Process32Next(snapshot, &pe32) != nil {
			break
		}
	}

	// 立即关闭 Job → 所有成员进程被强制终止
	windows.TerminateJobObject(job, 1)
	return nil
}
