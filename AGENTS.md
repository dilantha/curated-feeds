# Maintainer Instructions

This is a public open-source project. Treat every tracked file, commit, issue,
pull request, CI log and generated artefact as public.

## Scope And Workflow

- Track bugs, proposals and maintenance work in this repository's
  [GitHub Issues](https://github.com/dilantha/curated-feeds/issues).
  Use pull requests for changes.
- Keep private planning, account details and workstation administration
  outside this repo.
- Follow CONTRIBUTING.md. Edit feed sources and config rather than generated
  pages; preserve the list's editorial intent and existing licences.
- Run the tests and build validation documented in CONTRIBUTING.md.
- Do not commit, push, publish or change repository settings without the owner's
  instruction. Review the exact diff and staged files before any authorised commit.

## Privacy

- Never copy private vault notes, agent handovers, raw reader exports, browsing
  history, local configuration, screenshots or logs into this repository.
- Import only deliberately selected public subscriptions. A reader export can
  reveal private interests, account identifiers and authenticated feed URLs.
- Use official public feed URLs. Exclude credentials, userinfo, subscription
  tokens, signed URLs, private feeds, internal hostnames and private IP addresses.
  Review query parameters and redirects; HTTPS alone does not make a URL public.
- Use synthetic examples and test data. Do not include home paths, machine names,
  personal email addresses, client information or private infrastructure details.
- The existing curator name, bio and social links are the current published
  profile, not permission to add other personal information. Obtain explicit
  approval before expanding it.
- Review generated OPML, Markdown, workflow output and issue bodies as well as
  source changes. Do not paste raw network errors or diagnostic output publicly
  without checking for sensitive URLs, paths and response content.
- Check author and committer identities before authorised commits; use the
  owner's GitHub noreply identity. Never rewrite existing history unasked.
- If sensitive material is found, stop publication and report its location
  privately without repeating the value. Removing a file does not remove it from
  Git history; credential rotation and history cleanup need a separate decision.
