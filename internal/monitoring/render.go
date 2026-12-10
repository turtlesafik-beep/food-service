package monitoring

import (
	"fmt"
	"html"
	"strings"
	"time"
)

var monitorTimeZone = time.FixedZone("MSK", 3*60*60)

type problemInfo struct {
	Label  string
	Detail string
}

func baseProblems(cfg Config, snapshot Snapshot) map[string]problemInfo {
	problems := make(map[string]problemInfo)

	if !snapshot.DiskOK {
		problems["disk"] = problemInfo{
			Label:  "диск",
			Detail: "Не удалось прочитать свободное место: " + escaped(snapshot.DiskErr),
		}
	} else if snapshot.DiskFree < cfg.DiskFreeBytes {
		problems["disk"] = problemInfo{Label: "диск", Detail: diskDetail(cfg, snapshot, false)}
	}

	if !snapshot.MemOK {
		problems["memory"] = problemInfo{
			Label:  "память",
			Detail: "Не удалось прочитать память: " + escaped(snapshot.MemErr),
		}
	} else if snapshot.MemAvailable < cfg.MemAvailableBytes {
		problems["memory"] = problemInfo{Label: "память", Detail: memoryDetail(cfg, snapshot, false)}
	}

	if !snapshot.DBOK {
		problems["sqlite_read"] = problemInfo{
			Label:  "SQLite",
			Detail: "Ошибка чтения SQLite: " + escaped(snapshot.DBErr),
		}
	}
	if snapshot.IntegrityChecked && !snapshot.IntegrityOK {
		problems["sqlite_integrity"] = problemInfo{
			Label:  "целостность SQLite",
			Detail: "quick_check: " + escaped(snapshot.IntegrityErr),
		}
	}

	if !snapshot.SiteOK {
		problems["site"] = problemInfo{
			Label:  "сайт",
			Detail: "Сайт недоступен: " + escaped(snapshot.SiteErr),
		}
	}
	if !snapshot.AppOK {
		problems["app"] = problemInfo{
			Label:  "приложение",
			Detail: "Приложение не отвечает: " + escaped(snapshot.AppErr),
		}
	}

	return problems
}

// problemsForState applies the recovery thresholds. A disk or memory problem
// stays visible after the critical value improves, until it crosses the higher
// recovery threshold. This prevents an hourly alert flapping around one number.
func problemsForState(cfg Config, snapshot Snapshot, previous map[string]Problem) map[string]problemInfo {
	problems := baseProblems(cfg, snapshot)

	if _, active := previous["disk"]; active {
		switch {
		case !snapshot.DiskOK:
			problems["disk"] = problemInfo{
				Label:  "диск",
				Detail: "Не удалось прочитать свободное место: " + escaped(snapshot.DiskErr),
			}
		case snapshot.DiskFree >= cfg.DiskRecoverBytes:
			delete(problems, "disk")
		default:
			problems["disk"] = problemInfo{
				Label:  "диск",
				Detail: diskDetail(cfg, snapshot, snapshot.DiskFree >= cfg.DiskFreeBytes),
			}
		}
	}

	if _, active := previous["memory"]; active {
		switch {
		case !snapshot.MemOK:
			problems["memory"] = problemInfo{
				Label:  "память",
				Detail: "Не удалось прочитать память: " + escaped(snapshot.MemErr),
			}
		case snapshot.MemAvailable >= cfg.MemRecoverBytes:
			delete(problems, "memory")
		default:
			problems["memory"] = problemInfo{
				Label:  "память",
				Detail: memoryDetail(cfg, snapshot, snapshot.MemAvailable >= cfg.MemAvailableBytes),
			}
		}
	}

	return problems
}

func diskDetail(cfg Config, snapshot Snapshot, recovering bool) string {
	if recovering {
		return fmt.Sprintf(
			"Свободно %s из %s (%s), восстановление после %s",
			formatSize(snapshot.DiskFree),
			formatSize(snapshot.DiskTotal),
			formatPercent(snapshot.DiskTotal, snapshot.DiskFree),
			formatSize(cfg.DiskRecoverBytes),
		)
	}
	return fmt.Sprintf(
		"Свободно %s из %s (%s), порог %s",
		formatSize(snapshot.DiskFree),
		formatSize(snapshot.DiskTotal),
		formatPercent(snapshot.DiskTotal, snapshot.DiskFree),
		formatSize(cfg.DiskFreeBytes),
	)
}

func memoryDetail(cfg Config, snapshot Snapshot, recovering bool) string {
	if recovering {
		return fmt.Sprintf(
			"Доступно %s из %s (%s), восстановление после %s",
			formatSize(snapshot.MemAvailable),
			formatSize(snapshot.MemTotal),
			formatPercent(snapshot.MemTotal, snapshot.MemAvailable),
			formatSize(cfg.MemRecoverBytes),
		)
	}
	return fmt.Sprintf(
		"Доступно %s из %s (%s), порог %s",
		formatSize(snapshot.MemAvailable),
		formatSize(snapshot.MemTotal),
		formatPercent(snapshot.MemTotal, snapshot.MemAvailable),
		formatSize(cfg.MemAvailableBytes),
	)
}

func renderPanel(cfg Config, snapshot Snapshot) string {
	return renderPanelWithProblems(cfg, snapshot, baseProblems(cfg, snapshot))
}

func renderPanelWithProblems(cfg Config, snapshot Snapshot, problems map[string]problemInfo) string {
	status := "✅ всё в норме"
	if len(problems) > 0 {
		status = "⚠️ есть проблемы"
	}

	var builder strings.Builder
	builder.WriteString("🖥 <b>Мониторинг сервера</b>\n")
	builder.WriteString("🕒 Проверка: " + formatTime(snapshot.CollectedAt) + "\n")
	builder.WriteString("📊 Статус: " + status + "\n\n")

	builder.WriteString("<b>Ресурсы</b>\n")
	cpu := "н/д"
	if snapshot.CPUOK {
		cpu = fmt.Sprintf("%.0f%%", snapshot.CPUPercent)
	}
	if snapshot.LoadOK {
		cpu += fmt.Sprintf(" (LA %.2f / %.2f / %.2f)", snapshot.Load1, snapshot.Load5, snapshot.Load15)
	}
	builder.WriteString("• CPU: " + cpu + "\n")

	if snapshot.MemOK {
		builder.WriteString(fmt.Sprintf(
			"• RAM: %s / %s, доступно %s\n",
			formatSize(usedBytes(snapshot.MemTotal, snapshot.MemAvailable)),
			formatSize(snapshot.MemTotal),
			formatSize(snapshot.MemAvailable),
		))
		if snapshot.SwapTotal == 0 {
			builder.WriteString("• Swap: нет\n")
		} else {
			builder.WriteString(fmt.Sprintf(
				"• Swap: %s / %s\n",
				formatSize(usedBytes(snapshot.SwapTotal, snapshot.SwapFree)),
				formatSize(snapshot.SwapTotal),
			))
		}
	} else {
		builder.WriteString("• RAM: ❌ " + escaped(snapshot.MemErr) + "\n")
	}

	if snapshot.DiskOK {
		builder.WriteString(fmt.Sprintf(
			"• Диск: свободно %s / %s (%s)\n",
			formatSize(snapshot.DiskFree),
			formatSize(snapshot.DiskTotal),
			formatPercent(snapshot.DiskTotal, snapshot.DiskFree),
		))
	} else {
		builder.WriteString("• Диск: ❌ " + escaped(snapshot.DiskErr) + "\n")
	}

	hostUptime := "н/д"
	if snapshot.HostUptimeErr == "" {
		hostUptime = formatDuration(snapshot.HostUptime)
	}
	builder.WriteString("• Uptime сервера: " + hostUptime + "\n")
	builder.WriteString("• Uptime приложения: " + formatDuration(snapshot.AppUptime) + "\n\n")

	builder.WriteString("<b>Сервисы</b>\n")
	if snapshot.DBOK {
		builder.WriteString(fmt.Sprintf(
			"• SQLite: ✅ %s, %s, WAL %s\n",
			strings.ToUpper(snapshot.JournalMode),
			formatSize(uint64(snapshot.DBSize)),
			formatSize(uint64(snapshot.WALSize)),
		))
	} else {
		builder.WriteString("• SQLite: ❌ " + escaped(snapshot.DBErr) + "\n")
	}

	switch {
	case !snapshot.DBOK:
		builder.WriteString("• Целостность БД: н/д (БД недоступна)\n")
	case !snapshot.IntegrityChecked:
		builder.WriteString("• Целостность БД: ⏳ ещё не проверялась\n")
	case snapshot.IntegrityOK:
		builder.WriteString("• Целостность БД: ✅ " + formatTime(snapshot.IntegrityCheckAt) + "\n")
	default:
		builder.WriteString("• Целостность БД: ❌ " + escaped(snapshot.IntegrityErr) + "\n")
	}

	if snapshot.SiteOK {
		builder.WriteString(fmt.Sprintf(
			"• Сайт: ✅ %d OK, %s\n",
			snapshot.SiteStatus,
			formatLatency(snapshot.SiteLatency),
		))
	} else {
		builder.WriteString("• Сайт: ❌ " + escaped(snapshot.SiteErr) + "\n")
	}

	if snapshot.AppOK {
		builder.WriteString("• Приложение: ✅ /health, " + formatLatency(snapshot.AppLatency) + "\n\n")
	} else {
		builder.WriteString("• Приложение: ❌ " + escaped(snapshot.AppErr) + "\n\n")
	}

	builder.WriteString("<b>Проблемы</b>\n")
	if len(problems) == 0 {
		builder.WriteString("нет")
	} else {
		first := true
		for _, key := range problemOrder {
			problem, ok := problems[key]
			if !ok {
				continue
			}
			if !first {
				builder.WriteByte('\n')
			}
			first = false
			builder.WriteString("• " + problem.Label + ": " + problem.Detail)
		}
	}

	return builder.String()
}

func fallbackPanelText(now time.Time) string {
	return "🖥 <b>Мониторинг сервера</b>\n" +
		"🕒 Проверка: " + formatTime(now) + "\n" +
		"⏳ Панель создана. Первые данные появятся после следующей проверки."
}

func problemAlert(info problemInfo, now time.Time) string {
	return fmt.Sprintf(
		"⚠️ <b>Проблема: %s</b>\n%s\nПроверка: %s",
		info.Label,
		info.Detail,
		formatTime(now),
	)
}

func recoveryAlert(key string, snapshot Snapshot, now time.Time) string {
	var detail string
	switch key {
	case "disk":
		detail = fmt.Sprintf(
			"Свободно %s из %s (%s).",
			formatSize(snapshot.DiskFree),
			formatSize(snapshot.DiskTotal),
			formatPercent(snapshot.DiskTotal, snapshot.DiskFree),
		)
	case "memory":
		detail = fmt.Sprintf(
			"Доступно %s из %s.",
			formatSize(snapshot.MemAvailable),
			formatSize(snapshot.MemTotal),
		)
	case "sqlite_read":
		detail = fmt.Sprintf(
			"SQLite снова доступна (%s, %s).",
			strings.ToUpper(snapshot.JournalMode),
			formatSize(uint64(snapshot.DBSize)),
		)
	case "sqlite_integrity":
		detail = "Проверка целостности пройдена: " + formatTime(snapshot.IntegrityCheckAt) + "."
	case "site":
		detail = fmt.Sprintf(
			"Сайт снова доступен (%d OK, %s).",
			snapshot.SiteStatus,
			formatLatency(snapshot.SiteLatency),
		)
	case "app":
		detail = "Приложение снова отвечает (/health, " + formatLatency(snapshot.AppLatency) + ")."
	default:
		detail = "Показатель вернулся в норму."
	}

	label := problemLabels[key]
	if label == "" {
		label = key
	}
	return fmt.Sprintf(
		"✅ <b>Восстановлено: %s</b>\n%s\nПроверка: %s",
		label,
		detail,
		formatTime(now),
	)
}

var problemOrder = []string{
	"disk",
	"memory",
	"sqlite_read",
	"sqlite_integrity",
	"site",
	"app",
}

var problemLabels = map[string]string{
	"disk":             "диск",
	"memory":           "память",
	"sqlite_read":      "SQLite",
	"sqlite_integrity": "целостность SQLite",
	"site":             "сайт",
	"app":              "приложение",
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return "н/д"
	}
	return value.In(monitorTimeZone).Format("02.01.2006 15:04") + " MSK"
}

func formatDuration(value time.Duration) string {
	if value < 0 {
		value = 0
	}
	days := int64(value / (24 * time.Hour))
	value -= time.Duration(days) * 24 * time.Hour
	hours := int64(value / time.Hour)
	value -= time.Duration(hours) * time.Hour
	minutes := int64(value / time.Minute)

	switch {
	case days > 0:
		return fmt.Sprintf("%d д %d ч", days, hours)
	case hours > 0:
		return fmt.Sprintf("%d ч %d м", hours, minutes)
	default:
		return fmt.Sprintf("%d м", minutes)
	}
}

func formatLatency(value time.Duration) string {
	if value <= 0 {
		return "0 мс"
	}
	if value < time.Second {
		return fmt.Sprintf("%d мс", value.Milliseconds())
	}
	return fmt.Sprintf("%.1f с", value.Seconds())
}

func formatSize(value uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)
	switch {
	case value >= gib:
		return fmt.Sprintf("%.2f ГБ", float64(value)/gib)
	case value >= mib:
		return fmt.Sprintf("%.1f МБ", float64(value)/mib)
	case value >= kib:
		return fmt.Sprintf("%.0f КБ", float64(value)/kib)
	default:
		return fmt.Sprintf("%d Б", value)
	}
}

func usedBytes(total, free uint64) uint64 {
	if free >= total {
		return 0
	}
	return total - free
}

func formatPercent(total, free uint64) string {
	if total == 0 {
		return "н/д"
	}
	if free >= total {
		return "100%"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(free)/float64(total))
}

func escaped(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "неизвестная ошибка"
	}
	return html.EscapeString(truncateRunes(value, 300))
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}
