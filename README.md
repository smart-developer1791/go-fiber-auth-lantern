# 🏮 Lantern Festival Authentication

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.x-38B2AC?style=for-the-badge&logo=tailwindcss&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpinedotjs&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

✨ Immersive Chinese Lantern Festival 3D authentication with floating lanterns, moonlit night, fireflies, and traditional aesthetics. All visual effects are powered by pure SVG animation.

## ✨ Features

- 🏮 Floating red and gold lanterns with SVG animation
- 🌕 Full moon with atmospheric glow effects
- ✨ Fireflies and particle effects
- 🏯 Traditional Chinese architecture silhouettes
- 🌊 Water reflections and ripple effects
- 📜 Rising wish papers animation
- 🔮 Glassmorphism form design
- ⚡ Real-time async validation
- 🔐 Password strength meter
- 🔑 Session-based authentication
- 🔄 No page reload error handling

## 🛠 Tech Stack

- **Backend:** Go Fiber v2
- **Database:** GORM + Pure Go SQLite (no CGO)
- **Frontend:** Alpine.js + Tailwind CSS
- **Effects:** Pure SVG Animation
- **Auth:** bcrypt + secure sessions

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-lantern
cd go-fiber-auth-lantern
```

Install dependencies and run:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000)

## 🔑 Demo Account

```text
Email: demo@lantern.festival
Password: demo123456
Phone: +1 (555) 888-8888
```

## 📁 Project Structure

```text
go-fiber-auth-lantern/
|-- main.go              # Fiber server + handlers
|-- go.mod               # Go module
|-- render.yaml          # Render deployment
|-- .gitignore
|-- README.md
`-- templates/
    |-- login.html       # Login page with SVG
    |-- register.html    # Register with validation
    `-- dashboard.html   # Protected dashboard
```

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/login` | Login page |
| GET | `/register` | Registration page |
| GET | `/dashboard` | Protected dashboard |
| POST | `/api/login` | Authenticate user |
| POST | `/api/register` | Create account |
| POST | `/api/logout` | End session |
| POST | `/api/validate/email` | Async email check |
| POST | `/api/validate/password` | Password strength |
| POST | `/api/validate/phone` | Phone validation |

## 🎨 Visual Effects

All effects are pure SVG with native animation:

- **Floating Lanterns** - Multiple lanterns with gentle sway
- **Moon Glow** - Radial gradient with pulsing animation
- **Stars** - Twinkling opacity animation
- **Fireflies** - Moving particles with glow filter
- **Clouds** - Drifting auspicious cloud patterns
- **Water Reflections** - Expanding ellipse animations
- **Wish Papers** - Rising rotation transforms

## ⚙ Environment

No environment variables required. SQLite database auto-created.

---

## 🚀 Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
