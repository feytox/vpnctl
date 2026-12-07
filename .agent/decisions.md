# Решения

## 26-11-23 - Пин Xray ниже 26.9.8
- Решение: держать `XrayImage` на `ghcr.io/xtls/xray-core:26.6.27` (ниже `26.9.8`).
- Причина: Xray 26.9.8+ отклоняет REALITY ClientHello без X25519MLKEM768 key share, а клиенты на базе sing-box (Hiddify) его вырезают; версии 26.7.11-26.9.7 также отвергают sing-box по `minClientVer`.
- Отклоненная альтернатива: обновление до актуального Xray до исправления `SagerNet/sing-box#4520`.
