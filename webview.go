package main

import "github.com/wailsapp/wails/v2/pkg/options/windows"

// webviewMessages are what Wails tells about WebView2 on Windows before there
// is a window: when it is missing, old or has crashed.
func webviewMessages() *windows.Messages {
	return &windows.Messages{
		InstallationRequired: "Для работы нужен Microsoft WebView2 Runtime, а его нет на этом компьютере.\n\n" +
			"Нажмите OK, чтобы скачать и установить его. Установка идёт без окна, подождите.",
		UpdateRequired: "Microsoft WebView2 Runtime устарел.\n\n" +
			"Нажмите OK, чтобы скачать и установить новую версию. Установка идёт без окна, подождите.",
		MissingRequirements:  "Ember Studio: нужен WebView2",
		Webview2NotInstalled: "WebView2 Runtime не установлен",
		Error:                "Ember Studio",
		FailedToInstall: "Установить WebView2 Runtime не удалось. Без интернета скачайте на другом компьютере " +
			"Evergreen Standalone Installer: https://developer.microsoft.com/microsoft-edge/webview2/",
		DownloadPage:         "Для работы нужен WebView2 Runtime. Нажмите OK, чтобы открыть страницу загрузки. Версия не ниже ",
		PressOKToInstall:     " Нажмите OK, чтобы установить.",
		ContactAdmin:         "Для работы нужен WebView2 Runtime. Обратитесь к администратору.",
		InvalidFixedWebview2: "Указанная версия WebView2 не подходит.",
		WebView2ProcessCrash: "Компонент WebView2 аварийно завершился. Запустите программу заново: " +
			"текст SQL-редакторов сохранён в черновиках, открытые транзакции сервер откатит.",
	}
}
