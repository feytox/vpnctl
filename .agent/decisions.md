# Решения

## 26-11-23 - Пин Xray ниже 26.9.8
- Решение: держать `XrayImage` на `ghcr.io/xtls/xray-core:26.6.27` (ниже `26.9.8`).
- Причина: Xray 26.9.8+ отклоняет REALITY ClientHello без X25519MLKEM768 key share, а клиенты на базе sing-box (Hiddify) его вырезают; версии 26.7.11-26.9.7 также отвергают sing-box по `minClientVer`.
- Отклоненная альтернатива: обновление до актуального Xray до исправления `SagerNet/sing-box#4520`.

## 26-12-07 - Стабилизация на мобильных сетях (Vision + тюнинг keepalive/Hysteria2 + relay Vision)
- Решение: добавить VLESS + TCP + `xtls-rprx-vision` + REALITY на `VisionPort` (`2052`, вне диапазона `2054-2099` для relay), пробросить `Vision` через `relay` (`VisionPort`/`LocalVision` с автодовыделением в `install`/`update`), включить TCP keepalive в `sysctl` (`60s/10s/6`) и `sockopt` (`30s/10s`), а для Hysteria2 - `quic.maxIdleTimeout: 120s`, `ignoreClientBandwidth: true` (BBR вместо Brutal) и `hop_interval=30s` в ссылке.
- Причина: на мобильной сети gRPC (единый HTTP/2 TCP-сокет) и Hysteria2 без увеличенного idle-таймаута тихо зависают при таймаутах CGNAT и смене вышек. `XHTTPLink` оставлен вне `Links()`, так как апстримный `sing-box:latest` не поддерживает `xhttp` (`unknown transport type: xhttp`).
- Отклоненная альтернатива: перевод всей подписки в JSON-профиль `sing-box` (ломает совместимость с `relayLink` и простыми URI-клиентами) или `AnyTLS` (требует доменный сертификат).
