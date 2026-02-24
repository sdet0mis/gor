# GOR

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![OpenRouter](https://img.shields.io/badge/OpenRouter-1a1a1a?style=for-the-badge&logo=openai&logoColor=white)
![CLI](https://img.shields.io/badge/CLI-Tool-4EAAAF?style=for-the-badge)
![MIT License](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)

CLI utility for interacting with AI models through the OpenRouter API. Chat with multiple AI models directly from your terminal.

## ✨ Features

- **Multiple AI Models**: Support for OpenAI, Anthropic, Google, and more through OpenRouter
- **Streaming Responses**: Real-time chat experience with streaming output
- **Session Management**: Maintain conversation context across multiple exchanges
- **Lightning Fast**: Built in Go for superior performance
- **Customizable Templates**: Pre-configured prompts and model configurations

## 📋 Prerequisites

- **Go 1.24** or higher
- **Open Router Key** for authentication
- **Git** for version control

## Quick Start

### 1. Clone Repository

```bash
git clone https://github.com/murashovilya/gor.git
cd gor
```

### 2. Rename .env.example to .env and edit Key
```bash
cp .env.example .env
```

### 3. Run Application

```bash
go run main.go
```

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.
