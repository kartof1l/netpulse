package main

import "fmt"

type Verdict struct {
Level string `json:"level"`
Who   string `json:"who"`
Text  string `json:"text"`
}

func diagnose(p TargetProbe, c Chain, allDNSDead, up bool) Verdict {
if p.DNS.Kind == "blocked" {
return Verdict{"bad", "you", "🚫 Домен заблокирован локально (hosts / DNS / файрвол). Сервер ни при чём."}
}
if !up && p.HTTP.Kind == "timeout" {
return Verdict{"bad", "route", "⏱ HTTPS-порт не ответил (таймаут). Это блокировка TCP (файрвол/провайдер) или сервис лежит. Пинг при этом может быть — он не значит, что сервис работает."}
}
if !up && p.HTTP.Kind == "timeout" {
return Verdict{"bad", "route", "⏱ HTTPS-порт не ответил (таймаут). Это блокировка TCP (файрвол/провайдер) или сервис лежит. Пинг при этом может быть — он не значит, что сервис работает."}
}
if !up {
if c.Gateway.Kind == "timeout" {
return Verdict{"bad", "router", "Роутер молчит и наружу ничего не ходит. Проверь Wi-Fi/кабель."}
}
return Verdict{"bad", "isp", "Локалка жива, наружу не ходит — похоже, лёг провайдер."}
}
if !p.DNS.OK {
if allDNSDead {
return Verdict{"bad", "isp", "DNS не работает вообще — сдох DNS провайдера. Попробуй 1.1.1.1."}
}
return Verdict{"bad", "them", "Домен не резолвится, остальные живы — проблема на их стороне."}
}
switch p.TCP.Kind {
case "timeout", "unreachable":
return Verdict{"bad", "route", "Пакеты не доходят: сервер лежит или сломан маршрут."}
case "refused":
return Verdict{"bad", "them", "Сервер жив, но порт закрыт — их сервис не запущен."}
case "error":
return Verdict{"bad", "route", "Сетевая ошибка по пути к серверу."}
}
if !p.TLS.OK && p.TLS.Kind != "skip" {
return Verdict{"bad", "them", "TCP есть, TLS не проходит — проблема на их стороне."}
}
if p.HTTP.Kind == "http_error" {
return Verdict{"bad", "them", "Сервер отвечает ошибкой " + p.HTTP.Detail}
}
if !p.HTTP.OK && p.HTTP.Kind != "skip" {
return Verdict{"warn", "them", "Соединение есть, приложение молчит — их бэкенд тупит."}
}
total := p.DNS.MS + p.TCP.MS + p.HTTP.MS
if total > 1500 {
return Verdict{"warn", "route", fmt.Sprintf("Работает, но медленно (%d мс).", total)}
}
return Verdict{"good", "ok", "Всё летает, вопросов нет."}
}

func globalVerdict(c Chain, ts []TargetState, up bool) Verdict {
if !up {
if c.Gateway.Kind == "timeout" {
return Verdict{"bad", "router", "🔴 Проблема у тебя: роутер/локалка молчит."}
}
return Verdict{"bad", "isp", "🔴 Проблема у провайдера: наружу не ходит."}
}
bad, warn := 0, 0
for _, t := range ts {
if t.Verdict.Level == "bad" {
bad++
}
if t.Verdict.Level == "warn" {
warn++
}
}
switch {
case bad == 0 && warn == 0:
return Verdict{"good", "ok", "🟢 Интернет жив. Все сервисы отвечают."}
case bad == len(ts):
return Verdict{"bad", "you", "🔴 Не отвечает никто — проблема на твоей стороне."}
case bad > 0:
return Verdict{"warn", "them", fmt.Sprintf("🟡 У тебя всё ок. Лежат %d сервис(ов).", bad)}
default:
return Verdict{"warn", "route", "🟡 Интернет жив, но кое-что тупит."}
}
}