# openlingq

[![Discord](https://img.shields.io/discord/1582105755967037635?label=Discord&logo=discord&logoColor=white&color=5865F2&style=for-the-badge)](https://discord.gg/G7SZgjTDQr)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue?style=for-the-badge)](LICENSE)

An open source alternative to LingQ. Try it at [openlingq.richelieu.cloud](https://openlingq.richelieu.cloud).

Read and listen to things you like in the language you're learning. Click the words you don't know. The app remembers them, and brings them back in reviews until they stick.

New to a language? Start with a guided course: five-minute lessons from your first words up to C1, in Spanish, Italian, German, Russian, Ukrainian, Greek and Latin, taught from English, French or Spanish, with a daily goal and a streak, and every word joining your reviews. Then import books, articles, YouTube videos and podcasts. Mine the sentences you want to remember. Review with spaced repetition, export to Anki, and take all your data with you. Run it yourself with a single binary or a Docker image. See every screen in [`docs/screenshots`](docs/screenshots/README.md).

## Documentation

| | |
| --- | --- |
| **Get started** | [Quickstart](web/resources/docs/quickstart.mdx) · [Guided courses](web/resources/docs/courses.mdx) · [Reading](web/resources/docs/reading/index.mdx) · [Importing](web/resources/docs/importing/index.mdx) · [Listening](web/resources/docs/listening.mdx) · [Review and sentence mining](web/resources/docs/review.mdx) · [Your data](web/resources/docs/your-data/export.mdx) |
| **Self-host** | [Overview](web/resources/docs/self-hosting/index.mdx) · [Docker Compose](web/resources/docs/self-hosting/docker.mdx) · [Single binary](web/resources/docs/self-hosting/binary.mdx) · [Configuration](web/resources/docs/self-hosting/configuration.mdx) · [Speech](web/resources/docs/self-hosting/configuration.mdx#speech) · [Backups](web/resources/docs/self-hosting/backups.mdx) · [Upgrading](web/resources/docs/self-hosting/upgrading.mdx) |
| **AI assistants** | [Connect Claude or another MCP client](web/resources/docs/mcp/index.mdx) to your vocabulary |
| **Contribute** | [CONTRIBUTING.md](CONTRIBUTING.md) · [Set up the web app](web/resources/docs/contributing/index.mdx) · [Project layout](web/resources/docs/contributing/project-layout.mdx) · [Writing a course](web/resources/docs/contributing/writing-courses.mdx) · [API](web/api/openapi.yaml) |
| **Help** | [FAQ](web/resources/docs/faq.mdx) · [Discord](https://discord.gg/G7SZgjTDQr) · [Issues](https://github.com/alexisbcz/openlingq/issues) |

The same docs are built into the app, at `/docs` on any OpenLingQ server, in English, French and Spanish.

## Roadmap

- [ ] Native iOS and Android apps on the stores (they work today from source, in [`ios/`](ios) and [`android/`](android))
- [ ] Hosted version for people who don't want to self-host
- [ ] Find a better name for the project

Ideas and requests are welcome on [Discord](https://discord.gg/G7SZgjTDQr) or in the [issues](https://github.com/alexisbcz/openlingq/issues).

## Repository

- [`web/`](web): the server and the web app. [Laravel for Go](https://go.laravel.com), PostgreSQL, [Inertia](https://inertiajs.com) + React + TypeScript, Tailwind CSS, Vite+. It also serves the JSON API the apps use ([`web/api/openapi.yaml`](web/api/openapi.yaml)).
- [`ios/`](ios): the iPhone and iPad app. SwiftUI.
- [`android/`](android): the Android app. Kotlin and Jetpack Compose.
- [`discord/`](discord): Captain Haddock, the community Discord bot. Go.

## Contributing

Code, design, translations and bug reports are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md), and say hi on [Discord](https://discord.gg/G7SZgjTDQr) before anything big.

## License

[AGPL-3.0](LICENSE)
