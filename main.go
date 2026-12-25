package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

func main() {
	// 删除缩略图注册表
	deleteThumbnailRegistry()
	// 重设图标
	resetIcons()
	// 删除缩略图
	deleteThumbnailCache()

	fmt.Println("点击任意键退出...")
	bufio.NewReader(os.Stdin).ReadByte()
}

// deleteThumbnailCache 新创建的项目文件图标回归正常，但旧项目图标依旧存在，所以需要删除原有的缩略图缓存
func deleteThumbnailCache() {
	localAppData := os.Getenv("LOCALAPPDATA")

	dir := filepath.Join(localAppData, "Microsoft", "Windows", "Explorer")

	readDir, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println(`读取路径【%localappdata%\Microsoft\Windows\Explorer】下的文件失败，异常为：`, err)
	}

	for _, file := range readDir {
		path := filepath.Join(dir, file.Name())

		err := os.RemoveAll(path)
		if err == nil {
			fmt.Println(`已删除路径：`, path)
		} else {
			fmt.Println(`无法删除路径：`, path)
		}
	}

}

// resetIcons 把文件图标重设成原始图标
func resetIcons() {
	k, err := registry.OpenKey(registry.CLASSES_ROOT, `.clip\DefaultIcon`, registry.ALL_ACCESS)
	defer k.Close()
	if err != nil {
		fmt.Println(`打开键【.clip\DefaultIcon】失败，异常为：`, err)
		return
	}

	// 读取HKEY_CLASSES_ROOT\.clip\DefaultIcon的默认值，这个键的默认值就是原始图标的路径
	value, _, err := k.GetStringValue("")
	if err != nil { // 如果这个默认值读不到，直接退出这个函数，不去进行后续的写入操作
		fmt.Println(`读取键【.clip\DefaultIcon】默认值失败，异常为：`, err)
		return
	}
	fmt.Println(`键【.clip\DefaultIcon】的默认值为：`, value)

	k1, err := registry.OpenKey(registry.CLASSES_ROOT, `clipFile\DefaultIcon`, registry.ALL_ACCESS)
	defer k1.Close()
	if err != nil {
		fmt.Println(`打开键【clipFile\DefaultIcon】失败，异常为：`, err)
		return
	}

	// 把原始图标的路径写回去
	err = k1.SetStringValue("", value)
	if err != nil {
		fmt.Println(`写入注册表【clipFile\DefaultIcon】默认值失败，异常为：`, err)
	}
}

// deleteThumbnailRegistry 删除缩略图注册表
func deleteThumbnailRegistry() {
	k, err := registry.OpenKey(registry.CLASSES_ROOT, `.clip\ShellEx`, registry.ALL_ACCESS)
	defer k.Close()
	if err != nil {
		fmt.Println(`打开键【.clip\ShellEx】失败，异常为：`, err)
		return
	}

	// 删除其缩略图子键 {E357FCCD-A995-4576-B01F-234630154E96} {BB2E617C-0920-11d1-9A0B-00C04FC2D6C1}
	err = registry.DeleteKey(k, "{E357FCCD-A995-4576-B01F-234630154E96}")
	if err != nil {
		fmt.Println("删除缩略图子键{E357FCCD-A995-4576-B01F-234630154E96}异常，异常为：", err)
	}
	err = registry.DeleteKey(k, "{BB2E617C-0920-11d1-9A0B-00C04FC2D6C1}")
	if err != nil {
		fmt.Println("删除缩略图子键{BB2E617C-0920-11d1-9A0B-00C04FC2D6C1}异常，异常为：", err)
	}
}
