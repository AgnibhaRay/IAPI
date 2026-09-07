# IAPI officer dashboard

Next.js 15 app for the India Airfare Price Index (SIH26056). Copy is Price Statistics Division language — this is not a booking UI.

```bash
# from repo root, with Go API on :8088
cd web && npm install && npm run dev -- -p 3000
```

The app proxies `/backend/*` to `http://127.0.0.1:8088` (`IAPI_API_ORIGIN` to override).

| Route | What it shows |
|---|---|
| `/` | AAPI-D / AAPI-I / AAPI-M, live DEL–BOM fares, CPI CSV download |
| `/routes` | Route contributions + quote lineage |
| `/spread` | AAPI-AIR vs AAPI-OTA vs AAPI-SPREAD |
| `/quotes` | Filterable accepted quotes |
| `/sample` | Locked basket + CPI specification |
| `/architecture` | Interactive collection → compile → dashboard flow |
