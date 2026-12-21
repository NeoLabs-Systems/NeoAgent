<p align="center">
  <img src=".github/banner.jpg" alt="NeoAgent: the personal AI agent you host yourself" width="100%">
</p>

<h1 align="center">NeoAgent</h1>

<p align="center"><strong>The personal AI agent you host yourself.</strong></p>

<p align="center">
  Its own computer, a memory, a schedule and a voice.<br>
  On your hardware, with the model you choose.
</p>

<p align="center">
  <a href="https://github.com/NeoLabs-Systems/NeoAgent/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/NeoLabs-Systems/NeoAgent?style=flat-square&label=release&color=111827"></a>
  <a href="LICENSE"><img alt="AGPL-3.0 license" src="https://img.shields.io/badge/license-AGPL--3.0-a855f7?style=flat-square"></a>
  <a href="docs/docker.md"><img alt="Docker image" src="https://img.shields.io/badge/docker-ghcr.io-2496ed?style=flat-square&logo=docker&logoColor=white"></a>
  <a href="go.mod"><img alt="Written in Go" src="https://img.shields.io/badge/built_with-Go-00add8?style=flat-square&logo=go&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://github.com/NeoLabs-Systems/NeoAgent/releases/latest"><img alt="macOS" src="https://img.shields.io/badge/macOS-DMG-000000?style=for-the-badge&logo=apple&logoColor=white"></a>
  <a href="https://github.com/NeoLabs-Systems/NeoAgent/releases/latest"><img alt="Windows" src="https://img.shields.io/badge/Windows-EXE-0078d4?style=for-the-badge&logo=windows&logoColor=white"></a>
  <a href="https://github.com/NeoLabs-Systems/NeoAgent/releases/latest"><img alt="Linux" src="https://img.shields.io/badge/Linux-AppImage-fcc624?style=for-the-badge&logo=linux&logoColor=black"></a>
  <a href="https://github.com/NeoLabs-Systems/NeoAgent/releases/latest"><img alt="Android" src="https://img.shields.io/badge/Android-APK-3ddc84?style=for-the-badge&logo=android&logoColor=white"></a>
  <img alt="iOS coming soon" src="https://img.shields.io/badge/iOS-coming_soon-6b7280?style=for-the-badge&logo=apple&logoColor=white">
</p>

<p align="center">
  <a href="https://github.com/NeoLabs-Systems/umbrel-app-store"><img src="https://img.shields.io/badge/Install%20on-umbrelOS-5351fb?style=for-the-badge&amp;logo=umbrel&amp;logoColor=white" alt="Install on umbrelOS"></a>
  <a href="https://discord.gg/f59rg2RwUT"><img src="https://img.shields.io/badge/Join%20NeoLabs-Discord-5865F2?style=for-the-badge&amp;logo=discord&amp;logoColor=white" alt="Join the NeoLabs Discord"></a>
</p>

<p align="center">
  <a href="https://www.producthunt.com/products/neoagent-2?embed=true&utm_source=badge-featured&utm_medium=badge&utm_campaign=badge-neoagent-2" target="_blank" rel="noopener noreferrer"><img alt="NeoAgent - The next-gen self-hosted AI agent that works beyond chat | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1171573&theme=light&t=1781447653039"></a>
</p>

<p align="center">




https://github.com/user-attachments/assets/7e42c262-3528-424c-b88f-a447b5105e96



</p>


<table>
  <tr>
    <td width="33%" valign="top">
      <h3>🏠 On your hardware</h3>
      Home server, NAS, VPS or your own PC.<br>
      Desktop app, Docker or one script.
    </td>
    <td width="33%" valign="top">
      <h3>🔐 Yours</h3>
      Open source under AGPL-3.0.<br>
      Any model, local ones included.
    </td>
    <td width="33%" valign="top">
      <h3>✅ Asks, then acts</h3>
      Approval before risky actions.
    </td>
  </tr>
</table>

---

## 🚀 Install

| | | |
| --- | --- | --- |
| 🖥️ **Desktop app** | macOS, Windows, Linux. Installs and runs the server for you, no terminal. | [Download](https://github.com/NeoLabs-Systems/NeoAgent/releases/latest) |
| 🐳 **Docker** | Home servers, NAS boxes and VPS. | [Guide](docs/docker.md) |
| ☂️ **umbrelOS** | 1-click install via the NeoLabs Community App Store. | [App Store](https://github.com/NeoLabs-Systems/umbrel-app-store) |
| 📜 **Script** | macOS, or Linux x86_64. Needs `curl`. | [Guide](docs/getting-started.md) |

**Docker**

```bash
curl -fsSLO https://raw.githubusercontent.com/NeoLabs-Systems/NeoAgent/main/compose.yaml
docker compose up -d
```

**Script**

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/NeoLabs-Systems/NeoAgent/main/install.sh)
```

Then open **http://localhost:3333** (or your server's address). The first account you create is automatically assigned administrator privileges.

## ✨ What it does

<table>
  <tr>
    <td width="33%" valign="top"><b>🖐️ Its own computer</b><br>A private Linux desktop with browser and terminal. Watch it work or take over.</td>
    <td width="33%" valign="top"><b>🧠 Memory</b><br>People, preferences and decisions, kept apart from chat history. Browse it as a graph.</td>
    <td width="33%" valign="top"><b>⏰ 42 triggers</b><br>Schedules, new mail, calendar, GitHub, Home Assistant, location, weather and more.</td>
  </tr>
  <tr>
    <td valign="top"><b>🎙️ Voice</b><br>Live voice chats, a ringing call when it needs you, and an ESP32 wearable.</td>
    <td valign="top"><b>💬 25 chat channels</b><br>WhatsApp, Telegram, Signal, Discord, Slack, Teams, Matrix, iMessage and more.</td>
    <td valign="top"><b>📱 Devices</b><br>Its own Android emulator, plus your desktop with per-capability permission.</td>
  </tr>
  <tr>
    <td valign="top"><b>🎓 Learns by example</b><br>Teach Mode turns one demonstration into a reusable skill.</td>
    <td valign="top"><b>🛡️ Guardrails</b><br>Per-tool permissions, read-only integrations, password manager logins (Bitwarden, 1Password, KeePass, Vault) the model never sees.</td>
    <td valign="top"><b>👥 Multi-user</b><br>Each account gets its own memory, agents and cloud computer.</td>
  </tr>
</table>

**Models:** OpenAI, Anthropic, Google, xAI, OpenRouter, NVIDIA NIM, MiniMax, GitHub Copilot, Ollama and any OpenAI-compatible endpoint.

## 🧭 Explore it

| 💬 Chat | ⏰ Automation |
| --- | --- |
| ![NeoAgent comparing three flats in a table](docs/images/marketing/chat.jpg) | ![NeoAgent turning one sentence into a routine](docs/images/marketing/automation.jpg) |
| **🧠 Memory** | **🔎 Runs** |
| ![NeoAgent memory knowledge graph](docs/images/marketing/memory.jpg) | ![NeoAgent run timeline with tool steps](docs/images/marketing/runs.jpg) |

## 📚 Docs

| Start | Use | Run |
| --- | --- | --- |
| [Installation](docs/getting-started.md) | [Automation](docs/automation.md) | [Docker](docs/docker.md) |
| [Models](docs/models.md) | [Memory](docs/memory.md) | [Operations](docs/operations.md) |
| [Why NeoAgent](docs/why-neoagent.md) | [Integrations](docs/integrations.md) | [Security](docs/security-boundaries.md) |

Full docs: **[neolabs-systems.github.io/NeoAgent/docs](https://neolabs-systems.github.io/NeoAgent/docs/)**

## 🧪 Project status

- **Beta.** Maintained mainly by one person. Expect breaking changes.
- **Security.** Read the [security boundaries](docs/security-boundaries.md) before connecting sensitive accounts.
- **Help.** [Discussions](https://github.com/NeoLabs-Systems/NeoAgent/discussions) for questions, [Issues](https://github.com/NeoLabs-Systems/NeoAgent/issues) for bugs, [SECURITY.md](SECURITY.md) for vulnerabilities.

## 📄 License

[AGPL-3.0-only](LICENSE). The [licensing decision](docs/licensing.md) explains why.

<p align="center"><sub>Made with ❤️ by <a href="https://github.com/neooriginal">Neo</a> · <a href="https://github.com/NeoLabs-Systems">NeoLabs Systems</a></sub></p>
