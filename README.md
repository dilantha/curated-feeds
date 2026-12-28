<!-- feeds:intro:start -->
# Dilantha's Curated Feeds

The sites, blogs and podcasts I follow, sorted by topic.
<!-- feeds:intro:end -->

A personal collection for people who follow a subject.

**New to RSS? [Get started: choose a reader and import feeds](GETTING-STARTED.md).**
No GitHub account or software development tools needed.

[Download the latest reader bundle (ZIP)](https://github.com/dilantha/curated-feeds/releases/latest/download/curated-feeds.zip),
unzip it and open **START-HERE.html** in a browser or **START-HERE.pdf** in a PDF reader. It includes the full collection, individual
topics and instructions. Until the first release is published, use the
[individual downloads below](#opml-downloads).
The release's **Source code** archives are for developers; choose **curated-feeds.zip**.

## Browse

<!-- feeds:topics:start -->
| Topic | Description | Feeds |
| --- | --- | ---: |
| [AI coding](topics/ai-coding.md) | AI-assisted development, agents and LLM tools. | 17 |
| [Apple](topics/apple.md) | Apple news, Mac tips, Swift and podcasts. | 51 |
| [Self-hosting](topics/self-hosting.md) | Homelab, Linux, containers and networking. | 15 |
<!-- feeds:topics:end -->

## OPML downloads

<!-- feeds:downloads:start -->
| Collection | Feeds |
| --- | ---: |
| [Everything](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/all.opml) | 83 |
| [AI coding](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/ai-coding.opml) | 17 |
| [Apple](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/apple.opml) | 51 |
| [Self-hosting](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/self-hosting.opml) | 15 |
<!-- feeds:downloads:end -->

Choose one topic or Everything, then follow the
[download and import guide](GETTING-STARTED.md#download-a-collection).

## Make it your own

1. Fork this repo, or choose **Use this template** for a clean history.
2. Open **Actions** and enable workflows. The weekly check may need enabling separately.
3. Edit `config.yaml` with your title, tagline, name, bio, links and repository details.
4. Edit or delete files in `feeds/`. Copy the format to add a topic.
5. Commit to `main`. The build workflow updates OPML, topic pages and README tables.
6. Read through the README and change anything else that does not fit.

## Working locally

Requires Go 1.26 or later.

```sh
go test ./...
go run ./cmd/feeds import export.opml > feeds/my-topic.yaml
go run ./cmd/feeds build
go run ./cmd/feeds build --check
go run ./cmd/feeds check
```

Import keeps nested folder paths and leaves missing descriptions blank. Fill in
missing descriptions and site URLs before building.

The `opml/` and `topics/` folders contain generated files; edit `feeds/` instead.

Build checks validate sources without requiring generated files to be current.
Health checks flag problems for review; they never remove feeds.

## Suggest a feed

[Open a feed suggestion](../../issues/new?template=suggest-a-feed.yml) after
reading [CONTRIBUTING.md](CONTRIBUTING.md). I keep this collection small.

## About the curator

<!-- feeds:curator:start -->
I'm Dilantha Nanayakkara, a software engineer in Melbourne, Australia. These are the feeds I follow.

[Calm Code](https://calmcode.dev/) · [X](https://x.com/dilantha) · [Medium](https://medium.com/@dilantha)
<!-- feeds:curator:end -->

## Maintenance, credits and licences

I check feed health weekly. One `feed-health` issue tracks findings; a blocked
feed may simply reject GitHub's servers. Nothing is removed automatically.
GitHub may pause scheduled workflows in public repos after 60 days without
activity; check Actions and re-enable the schedule when needed.

For a more extensive collection of Apple developer blogs, see
[iOS Dev Directory](https://iosdevdirectory.com/).

The lists, descriptions, configuration, documentation and generated files use
[CC0-1.0](LICENSE): reuse them however you like, with no credit needed.
The Go code, tests and workflow scripts use [MIT](LICENSE-CODE): keep its notice
with the code. A link back is welcome. Linked articles and podcasts retain
their publishers' rights; these licences do not cover their content.
