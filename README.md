# iml-youtube-provider

An [Immerle](https://immerle.dev) `http` content provider backed by
[`yt-dlp`](https://github.com/yt-dlp/yt-dlp). Implements the three required
endpoints (`/search`, `/resolve`, `/download`) and opts out of the optional
browsing capabilities.

## Requirements

- Go 1.26+
- `yt-dlp` and `ffmpeg` on `PATH`

## Run

```bash
go run .                                # listens on :8080, no auth
AUTH_TOKEN=secret ADDR=:9000 go run .   # bearer auth + custom port
```

When `AUTH_TOKEN` is set, every request must carry
`Authorization: Bearer <AUTH_TOKEN>`. Register it in Immerle with
`config = {"headers":{"Authorization":"Bearer secret"}}`.

## Endpoints

| Path                     | Behaviour                                  |
| ------------------------ | ------------------------------------------ |
| `GET /search?q=&limit=`  | `yt-dlp ytsearchN` → `{"results":[Track]}` |
| `GET /resolve?id=`       | `yt-dlp --dump-json` → `{"result":Track}`  |
| `GET /download?id=`      | streams bestaudio transcoded to mp3        |
| optional browse endpoints| `404` (opted out)                          |

## ⚠️ Legal notice

This is a **technical mechanism, not an endorsement of any particular use.**
`yt-dlp` is a neutral, legal tool; the legality of running this provider depends
entirely on **what content you access and redistribute**, and on the laws of
your jurisdiction.

- Downloading or restreaming content outside YouTube's player generally
  violates YouTube's Terms of Service.
- Most content on YouTube is copyrighted. Serving it to others is distribution
  of protected works and may be unlawful without the rights holders' consent.
- **You — the operator of any instance — are solely responsible** for ensuring
  you have the legal right to access, store and distribute whatever content you
  serve. The author provides the code only and disclaims all responsibility and
  liability for how it is deployed or used.

If you want a clearly lawful setup, point the handlers at a licensed or
public-domain source (Jamendo, Internet Archive, Free Music Archive). The
provider contract is identical — only the source in the three handlers changes.

## Docker / CI

Merges to `main` build and publish `ghcr.io/ermos/iml-youtube-provider` (tags:
the new version + `latest`). The version is bumped automatically from the merged
PR's conventional-commit title (squash-merge recommended):

- `fix: …` → patch
- `feat: …` → minor
- `feat!: …` or a `BREAKING CHANGE:` footer → major
- anything else → patch (default)

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a network
service, you must make the corresponding source available to its users.
