<!-- feeds:intro:start -->
# Dilantha's Curated Feeds

The sites, blogs and podcasts I follow, sorted by topic.
<!-- feeds:intro:end -->

A personal collection for people who follow a subject.

## Browse

<!-- feeds:topics:start -->
| Topic | Description | Feeds |
| --- | --- | ---: |
| [Apple](topics/apple.md) | Apple news, Mac tips, Swift and podcasts. | 51 |
<!-- feeds:topics:end -->

## OPML downloads

<!-- feeds:downloads:start -->
| Collection | Feeds |
| --- | ---: |
| [Everything](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/all.opml) | 51 |
| [Apple](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/apple.opml) | 51 |
<!-- feeds:downloads:end -->

Right-click a download and choose “Save link as”, then use your reader's
“Import OPML” command. Importing creates a one-off copy.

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

## About the curator

<!-- feeds:curator:start -->
I'm Dilantha Nanayakkara, a software engineer in Melbourne, Australia. These are the feeds I follow.

[CalmCode](https://calmcode.co) · [X](https://x.com/dilantha) · [Medium](https://medium.com/@dilantha)
<!-- feeds:curator:end -->

## Status

Stage 1 scaffold. Curator wording, feed selection and health findings await
review. Publication documentation and GitHub workflows follow in Stage 3.

For a more extensive collection of Apple developer blogs, see
[iOS Dev Directory](https://iosdevdirectory.com/).
