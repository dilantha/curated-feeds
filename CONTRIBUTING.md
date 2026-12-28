# Contributing

Suggest a feed through the issue form. Include its official public feed URL,
site URL, topic and a short explanation. I choose what fits this personal list.
Feeds should have posted within twelve months and should not mainly publish
deals, press releases or content farming; official sources are welcome.

For a pull request, edit only `feeds/*.yaml` for list changes. Use Australian
English and original, factual descriptions. Do not invent my opinions.
Use each feed URL in one topic only. Mark busy feeds `noisy: true`; an approved
age exception uses `allow_stale: true`. Generated files need not be updated.

For code changes, add relevant tests and run:

```sh
go test ./...
go run ./cmd/feeds build --check
```

Lists and documentation use CC0-1.0; code and workflows use MIT. Contributions
use the corresponding licence. Follow the code of conduct.

## Privacy before submitting

Issues, pull requests, commits and Actions logs are public. Submit only official
public feeds. Do not include private reader exports, authenticated or signed feed
URLs, subscription tokens, personal contact details or unredacted diagnostics.
Use synthetic data for tests and examples. Review generated OPML and pages too:
they reproduce source URLs. Keep private incident details out of public issues.

## Reader releases

Bundle generation requires Pandoc and WeasyPrint 68.0 on PATH. CI installs
both renderers, runs the bundle integration test, and generates a complete
preview ZIP (version v0.0.0) as the reader-bundle workflow artefact. HTML and PDF are generated
from the same guide; the PDF uses the HTML print stylesheet. Install Pandoc with
your system package manager and install WeasyPrint in a Python environment:

```sh
python3 -m venv /tmp/feed-guide-renderers
source /tmp/feed-guide-renderers/bin/activate
python3 -m pip install 'weasyprint==68.0'
```

WeasyPrint also needs Pango system libraries; see its
[platform installation instructions](https://doc.courtbouillon.org/weasyprint/stable/first_steps.html#installation).
On macOS, if a Python environment cannot find installed Homebrew libraries,
set the library search path to the directory containing those libraries before
running the bundle command, as described in that guide.

The bundle command validates YAML and generates fresh OPML without modifying
checked-in exports. It packages only OPML, the maintained getting-started guide
(as HTML, PDF and plain text with a version and file list), and both licences. It does not
include source code, local files or development artefacts. Preview a bundle with:

```sh
go run ./cmd/feeds bundle --version v1.0.0 --output /tmp/curated-feeds.zip
```

Before an owner-authorised release, run the tests and build check above. Extract
the ZIP and follow the HTML or PDF guide in a supported reader, checking the expected
folders and feed counts. Use a separate local account or clean test profile to
avoid changing existing subscriptions. Check official reader documentation when
updating import instructions. Review the archive contents and public feed URLs.

After approval, a maintainer creates and pushes a new vMAJOR.MINOR.PATCH tag on
the reviewed commit. The Release reader bundle workflow tests that exact tagged
revision, validates sources, generates and validates every bundled OPML file,
and publishes a GitHub Release with curated-feeds.zip. Never reuse release tags.
The stable README download points to that asset on the latest release. Release
notes include GitHub's changes since the previous release; readers can compare
versions there before updating their subscriptions. Re-importing does not remove
retired feeds, and duplicate handling depends on the reader.
