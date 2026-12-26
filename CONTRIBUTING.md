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
