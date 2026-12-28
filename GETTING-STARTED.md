# Start reading with RSS

Choose a reader, download one collection and import it. You do not need a
GitHub account, Git or a command line. Start with one topic; you can add more later.

## What are RSS and OPML?

RSS lets a website send its latest articles to a **feed reader**: an app that
gathers updates from the sites you choose. Think of it as an inbox for reading.
Following a feed usually costs nothing, but does not unlock paid articles.
Some feeds contain only headlines or summaries; open the article to read more.

- A **site link** opens the publisher's website for browsing.
- A **feed URL** is the address your reader checks for updates from one source.
  It may open as code in a browser. RSS, Atom and JSON Feed are feed formats.
- An **OPML file** is a list of feed addresses, often arranged in folders.
  Importing it subscribes you to several sources at once. It contains neither
  the articles themselves nor your read history.

## Choose a reader

Details checked against the official sources below on **26 December 2026**.
Both choices have a free option; no paid subscription is needed to try a topic.

| Reader | Where it works | Cost and account | Main trade-off |
| --- | --- | --- | --- |
| [NetNewsWire](https://netnewswire.com/) | Mac, iPhone and iPad | Free and open source. Local reading needs no reader-service account; optional iCloud sync needs an Apple Account. | A simple Apple-only option. Local subscriptions stay on that device unless you enable syncing. |
| [Feedly News Reader](https://feedly.com/news-reader) | Web browser on Windows, Mac or Linux; iOS and Android apps | Free Basic account: up to 100 sources and three folders (called “Feeds”). Paid upgrades are optional. A Feedly sign-in is required. | Syncs across platforms through Feedly's service. Folder and source limits matter when importing; OPML import uses the web app. |

NetNewsWire's [setup guide](https://netnewswire.com/help/mac/6.1/en/getting-started.html)
explains local accounts; its [FAQ](https://netnewswire.com/frequently-asked-questions.html)
explains iCloud sync. Feedly's [official Basic limits](https://help.feedly.com/article/43-how-can-i-cancel-the-subscription)
and [News Reader page](https://feedly.com/news-reader) describe its free option
and mobile apps. Check [paid options](https://feedly.com/i/pro) in your account
before upgrading; prices and billing terms can vary. The free folder limit may
not accommodate all the nested groups in this collection: start small and check
the import result rather than paying just to try RSS.

## Download and unzip a bundle

For a single download, open the
[latest reader bundle](https://github.com/dilantha/curated-feeds/releases/latest/download/curated-feeds.zip).
If no release is available yet, use the individual files in the next section.
On a release page, expand **Assets** and choose **curated-feeds.zip**;
**Source code (zip)** and **Source code (tar.gz)** are developer archives.

1. Save **curated-feeds.zip** to Downloads (or Files on a phone or tablet).
2. On a Mac, double-click the ZIP. On Windows, right-click it and choose
   **Extract All**, then **Extract**. In iPhone/iPad Files, tap the ZIP.
   On Android, use your file manager's **Extract** option if available.
3. Open the extracted **curated-feeds-v…** folder, then **START-HERE.html** or **START-HERE.pdf**.
   Each identifies the release version and each file.
4. Open the **opml** folder when your reader asks which file to import.
   Choose one topic, or **all.opml** for Everything. Do not select the ZIP.

The ZIP includes this guide for offline reading and the applicable licences.
You need internet access to install a reader, open external help links and fetch articles.

## Download a collection

1. Choose one file below. **Everything already includes every topic**; do not
   import it as well as the individual topics.
2. On a computer, right-click the download link (Control-click on a Mac) and
   choose **Save link as** or **Download linked file**. Save it in Downloads.
   On a phone or tablet, touch and hold the link and choose its download option.
   If it opens instead, use the browser's Share or Save option to save the file;
   on iPhone or iPad choose **Save to Files** and remember the location.
3. Keep the filename ending in `.opml`, such as `ai-coding.opml`. Follow your
   reader's import instructions below and select that saved file.

| Collection | Download | Browse before importing |
| --- | --- | --- |
| AI coding | [ai-coding.opml](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/ai-coding.opml) | [AI coding sites](https://github.com/dilantha/curated-feeds/blob/main/topics/ai-coding.md) |
| Apple | [apple.opml](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/apple.opml) | [Apple sites](https://github.com/dilantha/curated-feeds/blob/main/topics/apple.md) |
| Self-hosting | [self-hosting.opml](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/self-hosting.opml) | [Self-hosting sites](https://github.com/dilantha/curated-feeds/blob/main/topics/self-hosting.md) |
| Everything | [all.opml](https://raw.githubusercontent.com/dilantha/curated-feeds/main/opml/all.opml) | [All topics](https://github.com/dilantha/curated-feeds/blob/main/README.md#browse) |

If you received this guide in a collection bundle, unzip the bundle first and
choose the matching `.opml` file from its `opml` folder instead of downloading
it again. The links above always point to the current online collection.

## Import into NetNewsWire

These steps were checked against the official **6.1 help books**, linked below.
The website now advertises NetNewsWire 7; the available detailed import help is
for 6.1. The bundled Everything OPML was also imported into a temporary local account
in NetNewsWire 7.4.1 on 28 December 2026; all three topic folders appeared.
The test account was removed afterwards.
If your menus differ, consult [NetNewsWire Help](https://netnewswire.com/help/).

### Mac

1. Install NetNewsWire from its official website and open it.
2. In the menu bar choose **File → Import Subscriptions…**.
3. If asked, select the destination account. Use **On My Mac** for local reading,
   or your configured sync account to share subscriptions between devices.
4. Select your downloaded `.opml` file and click **Open**.
5. Wait for articles to arrive, then select a folder or source in the sidebar.
   The first iCloud sync can take several minutes.

To add just one feed, copy its **RSS feed** link from a topic page. In
NetNewsWire click **+ → New Web Feed**, paste the address and confirm the
subscription, choosing an account and folder if prompted.

Sources: [Mac import](https://netnewswire.com/help/mac/6.1/en/import-opml.html)
and [Mac setup and adding feeds](https://netnewswire.com/help/mac/6.1/en/getting-started.html).

### iPhone or iPad

1. Install NetNewsWire from the App Store link on its official website.
2. Save the `.opml` file in **Files** as described above.
3. Open NetNewsWire's **Feeds** screen, tap **Settings**, then
   **Import Subscriptions**.
4. Choose the destination account if asked, then select the file in Files.
5. Wait for the initial refresh, then open a folder and select a source.

For one feed, copy its **RSS feed** link from a topic page, tap the **Add Feed**
button on the Feeds screen, paste the address, choose the account and folder,
then tap **Add**.

Sources: [iPhone/iPad import](https://netnewswire.com/help/ios/6.1/en/import-opml.html)
and [adding a feed](https://netnewswire.com/help/ios/6.1/en/adding-feeds.html).

## Import into Feedly

Steps checked against Feedly's online documentation on **26 December 2026**;
the web service has no version number stated in that guide.

1. Open [Feedly News Reader](https://feedly.com/news-reader) in a web browser
   and create a free account or sign in.
2. Open the [OPML import page](https://feedly.com/i/cortex) in the same browser.
3. Select **Choose OPML file**, then select your downloaded `.opml` file.
4. Allow the import to finish. Check the sources and folders in your sidebar,
   including any skipped sources or account-limit messages.
5. Open a source to read. To read on mobile, install the official Feedly app
   linked from its website and sign in with the same account. Import is available
   in the web app, not the mobile apps.

For one feed, copy its **RSS feed** link from a topic page. In Feedly's web app
open **Follow Sources**, paste the address in the search box, select the matching
source, choose **Follow** and select a folder. You do not need RSS Builder for
an existing public RSS feed.

Sources: [OPML import](https://docs.feedly.com/docs/import-and-export-sources-with-opml)
and [following a feed URL](https://help.feedly.com/article/288-how-to-follow-a-feed-in-your-feedly-account).

## Find an individual feed

For this collection, use the **RSS feed** link on a topic page. When adding a
site yourself, remember that its homepage address and feed address are different.
Many readers can discover a feed from the homepage, but this does not always work.

1. Look on the site's homepage, footer or About page for **RSS**, **Atom**,
   **Subscribe** or a feed icon. Copy the link address into your reader.
2. If there is no link, addresses ending in `/feed` or `/rss.xml` are common
   places to try after the site's domain. These are guesses, not universal rules.
3. On a desktop browser, an optional next step is **View Page Source** (often
   in the page's right-click menu). Use Find to search for `application/rss+xml`
   or `application/atom+xml`. A declaration such as
   `<link rel="alternate" type="application/rss+xml" href="/feed">` advertises
   a feed: use the address in `href`. If it begins with `/`, keep the site's
   domain before it; for example, `/feed` becomes `https://example.org/feed`.

Paste the resulting feed URL into the reader's add-feed box. Some modern sites
have stopped offering feeds or never offered one. If discovery fails, check the
publisher's help or ask whether a public feed exists; do not assume every site
can be followed through RSS.

## Make the subscriptions yours

Imports include topic folders and groups; readers may flatten nested folders.
Rename or move subscriptions using your reader's folder controls. A folder is
only an organising tool, not a separate paid subscription.

Start by reading one folder. There is no need to clear every unread item.
Use **Mark all as read** when you want a fresh start. Topic pages label busy
sources **High volume**; OPML does not automatically mute those feeds. Put them
in a separate folder, or unsubscribe if they crowd out the reading you enjoy.

To stop following a source, open its menu (right-click on desktop, or use the
source's options on mobile) and look for **Unsubscribe**, **Unfollow** or
**Delete Feed**. Check the confirmation refers to the intended source before
deleting a whole folder. Feedly's [source management guide](https://docs.feedly.com/docs/manage-your-sources)
explains moving and removing sources. Removing a feed here changes only your
reader; it does not change this collection.

## Keep up with collection changes

An OPML import is a **snapshot**. Your reader keeps fetching new articles from
the imported sources, but later additions, removals and reorganisations in this
collection do not automatically change your subscriptions.

Bookmark the [collection page](https://github.com/dilantha/curated-feeds) and
check the topic lists occasionally. The [change history](https://github.com/dilantha/curated-feeds/commits/main/)
shows dated updates; select an entry to see what changed. If using a release
bundle, check the [releases page](https://github.com/dilantha/curated-feeds/releases)
for a newer version when available.

In most readers, importing **merges into existing subscriptions** rather than
replacing them. Re-importing a newer snapshot can duplicate entire folders,
even if individual feed addresses are recognised.

Before importing again, export a backup from your reader, compare your current
subscriptions with the topic list, and check the reader's duplicate handling.
If unsure, try a small OPML in a separate local account or temporary folder
first, where supported, and inspect the result before importing the full list.
Feedly says imports add new sources without removing existing ones. Other
readers or sync services may handle repeated addresses and folders differently;
changed feed URLs can create a second subscription even when titles match.
Adding only the individual new feeds is often easiest. Remove unwanted old
subscriptions yourself; re-importing does not undo your earlier choices.

## If something goes wrong

| Problem | What to try |
| --- | --- |
| The download opens as XML or code | This is normal for OPML. Go back and save the link, or save the opened file. Keep `.opml`; do not save a screenshot or copy the page into a word processor. |
| No import command | Check the instructions for your platform. Feedly imports through its web app. In NetNewsWire on iPhone/iPad, return to Feeds and open Settings. For different versions, use the official help links above. |
| The file cannot be selected | Unzip a bundle first. Check that the file is an `.opml` file rather than an HTML page, ZIP or shortcut. Download it again using the direct links above. |
| Duplicate subscriptions or folders | Avoid importing Everything plus topics. Compare the feed addresses before removing duplicates; similarly named sources may be different. Back up first and keep the subscription whose saved items you need. |
| Some sources are missing | Check account source/folder limits, collapsed folders and any import messages. Try adding one missing feed by its RSS feed link. |
| A feed fails to load or has no recent articles | Wait for the first refresh, then retry later. Check the publisher's site and the topic page's current RSS feed link. A quiet site may simply have no new posts; a publisher may also block a reader or change its address. One failed source does not mean the whole import failed. |

### Check a failing feed

For a public RSS or Atom address, a feed validator can explain malformed XML
or missing required fields. The [W3C Feed Validation Service](https://validator.w3.org/feed/)
accepts a feed URL when available. It checks an individual feed, **not an OPML
collection**. Submit only an official public address, never a private or
account-specific subscription URL. Errors can help a publisher fix a feed;
warnings do not necessarily prevent a reader from displaying it, and a valid
feed can still be blocked by a particular reader.

As checked on 27 December 2026, W3C's validators are temporarily suspended;
see [service status](https://status.w3.org/incidents/rldclvrkyfxb). If the
validator is unavailable, retry later and use the publisher's site and your
reader's error message to narrow down the problem in the meantime.

If a listed address stays broken, [report it](https://github.com/dilantha/curated-feeds/issues)
with the public source name and a brief description. Reporting needs a GitHub
account; reading and downloading do not. Never include account tokens, private
subscription addresses or unredacted diagnostic logs.

---

This guide is the maintained source for online and bundled getting-started
instructions. Release packaging reuses it rather than maintaining a second copy.
Documentation is [CC0-1.0](https://github.com/dilantha/curated-feeds/blob/main/LICENSE);
linked publishers' content retains its own rights.
