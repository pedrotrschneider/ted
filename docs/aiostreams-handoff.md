# AIOStreams migration research — continuation handoff

Updated December 8, 2026, after direct checks, formatter retests and the authorized narrow trial implementation. The owner is trialing AIOStreams as their only Stremio add-on before deciding whether TED should use it exclusively. **Footer parsing/stripping and native Favorite cache scope are implemented; the AIOS-only migration and preference-identity redesign remain deferred.** The owner also requested commits/pushes in both repositories and CI monitoring. Do not rebuild the canceled standalone tool.

## Read first

- [AGENTS](../AGENTS.md): engineering and authorization boundaries.
- [PROJECT](../PROJECT.md): current product requirements, especially source aggregation/history and source identity.
- [IMPLEMENTATION](../IMPLEMENTATION.md): checkpoint and unrelated work to preserve.
- [Source migration review](source-aggregation-review.md): architecture, code map, compatibility risks and original effort estimate.
- [Hosting options](aiostreams-hosting-options.md): public candidates, Oracle evaluation and evidence limits.

TED is `/Users/ptrschneider/Projects/ted`; Teddy is the separate sibling `/Users/ptrschneider/Projects/teddy`. Shared guidance lives in TED. Initial direct tests used TED `6cff8a1336e6322b04d54be0e833b2a1693a68af` and Teddy `39f8efeaab365da1321efa25691a514ae995d980`; the cache reproduction/implementation uses Teddy `18ca0acec6e9cced9b7f52de72728abfa16fb034` plus the scoped fix. Recheck both working trees/HEADs before more work because other chats use them. Current evidence is `.devbox/aiostreams-handoff-20261208-1KmyJC/implementation-coxorQ/`; no home-server deployment or GUI operation was requested.

## Agreed direction

1. Trial AIOStreams as the owner's only Stremio add-on using the existing integration first. The earlier proposed replacement of administrator Stremio discovery with AIOS-only TED is deferred until the owner decides after that trial. Ordinary users continue to use the shared server source setup.
2. **Keep Cinemeta directly** for catalog/discovery, initial schedules, IMDb and stable source identities. Keep TED's existing TMDb/TVDB enrichment, artwork overrides, selected series layouts, cast and people behavior.
3. **AIOMetadata is rejected completely**, including as a fallback or deferred migration. Do not reopen that proposal.
4. Keep personal Stremio links only for two-way watched-state synchronization. Retire only shared discovery during a future migration; preserve history, mappings, downloads and historical migrations. The owner subsequently approved resetting **all shared stream Favorites/Recent at that migration**. Original add-on provenance and old preference-key mapping are not required. Design a new AIOS preference identifier later; do not reset data or choose that identifier during research.
   The owner also approved filtering invalid source entries with useful diagnostics. Missing torrent/video hashes is supported through the existing direct-URL path without RD Direct Play; do not filter otherwise valid sources for missing hashes or treat them as a migration blocker.
5. **Test public instances before self-hosting**, starting with the owner's Yeb/ForTheWeak configuration.
6. The owner wants several configured AIOStreams instances as primary/fallback endpoints when one is unavailable. This runtime feature is desired but not implemented. A successful empty stream list is not an outage; instance fallback must not silently change an already selected release/file. Exact error policy, endpoint ordering, release/file equivalence and credential fencing need validation.
7. Preserve independence from home power/network outages. The owner was unable to watch remotely during a home power outage and wants the option of a future independent Teddy "Stremio mode" with later playback-event synchronization. **Do not design or implement that mode now.** It explains why a home-only AIOStreams instance is undesirable. An external VPS is still self-hosting; its essential database/secrets/networking must not depend on home.
8. Oracle Always Free is a possible later option, not the current priority or an authorized deployment. No cloud account, VM, subscription or new media backend is selected.

The live application still uses the existing shared administrator Stremio discovery account. No AIOStreams adapter, endpoint settings, failover system or native DTO change has been implemented.

## Critical API clarification

Cinemeta handles title search. After choosing a title/episode, TED requests streams for its known canonical ID.

| Interface | Role |
| --- | --- |
| Normal Stremio `stream` resource | Existing protocol TED can potentially reuse against AIOStreams |
| AIOStreams `GET /api/v1/search` | Optional alternative JSON representation of stream lookup by known `type` and `id` |

The owner explicitly requested testing **both** routes. The Search API does not replace Cinemeta search and is not inherently required for migration. Its enabled/disabled state alone cannot establish host compatibility. Earlier advice overstated its necessity; the active reviews have been corrected.

Correct Search API URL: `https://aiostreams.fortheweak.cloud/api/v1/search`.

Pass query parameters `type` and `id`. Authentication is `Authorization: Basic base64(uuid:password)`. Use the original configuration password, **not** the encrypted token in a Stremio manifest path. The owner does not want to post UUID/password in chat; obtain any missing credentials through secure owner-controlled local input. The password was never provided to this chat.

## Private manifest access

The owner supplied a Yeb manifest. To avoid requiring them to paste the long URL again, it is preserved separately in this local ignored file:

`/Users/ptrschneider/Projects/ted/.devbox/aiostreams-handoff-20261208-1KmyJC/manifest-url.txt`

The containing directory is mode `0700`, file mode `0600`. **Read it programmatically without printing it.** Do not copy its contents into tracked documentation, command arguments, logs, a handoff prompt, or search-engine queries. Use it only for authorized direct requests. It includes the configuration UUID/path token; the original Search API password is absent. During direct testing the owner entered that password through hidden Terminal input into a mode-0600 `api-password.txt` in the same ignored directory. That temporary file was removed after the requests; a later authenticated test needs fresh secure local input, never the encrypted manifest token. If the manifest file is unavailable, request it securely.

The ordinary source route replaces the final `manifest.json` with `stream/{type}/{id}.json`, retaining the configuration path. TED's current construction/validation is in [protocol.go](../internal/addons/protocol.go).

## Owner formatter retest — current Stremio trial

At `06:33–06:34 UTC`, the protected manifest again returned 200 and advertised 2.38.1 (0.841 s). Three bounded ordinary requests returned Matrix **13** results (3.805 s), Breaking Bad S1E1 **15** (1.999 s) and S1E2 **15** (2.749 s), all HTTP 200. Valid final `hash:<40-hex>` description lines appeared on **13/14/14** results respectively. All **43** stream names began with `⚡` and all had `behaviorHints.bingeGroup`. The response fields were `name`/`description`, not `title`. One result per episode lacked a hash and remains a supported direct-URL candidate.

All **25** footer hashes whose filename/size/video-hash tuple uniquely matched the earlier structured API sample matched exactly; two additional S1E1 footer hashes had no unique earlier comparator. All 15 S1E2 groups matched groups present in S1E1; 11 distinct groups were shared. Thirteen S1E2 results shared a torrent hash with S1E1 across different filenames. Three shared groups had multiple candidates, so they remain matching hints rather than exact file pins. No playback/automatic-next behavior was tested.

At retest, TED preserved generic binge groups but did not yet parse footer fields. The authorized implementation now validates and strips the versioned `[TED-AIOS:1]` final line, preserving explicit `infoHash` precedence and the existing exact-file RD path. Real-Debrid cache hints can supply the green badge without choosing transport or setting In RD Account; a scoped lightning prefix is only a fallback for unknown footer cache status. Hashless sources retain direct URLs. The versioned protocol, not the earlier hash-only draft, is the supported formatter contract.

The above retest predates implementation. Later bounded requests at `07:21 UTC` found the supported versioned footer on all **13 movie / 15 episode** results. An isolated copy of the production parser accepted all 28, recovered **13/14** hashes, produced **13/15** green indications and removed every footer; no media/RD/history route was requested. Current logs are in `implementation-coxorQ/`; the earlier raw/redacted records remain `markers-46OTmF/`. Raw responses stay private mode 0600. See [the detailed retest](source-aggregation-review.md#owner-formatter-retest-and-current-stremio-trial) and [supported footer](source-aggregation-review.md#supported-one-line-formatter-footer).

The later owner playback failure on TED 0.3.11 was investigated through TED's uploaded Android logs and read-only RD inventory API, not local Mac logs. Two identified packs have unique correct filenames but approximate AIOS byte hints; discovery now uses the unique filename within the supplied torrent/hash/index and pins RD's verified path/bytes afterward. Empty magnet metadata remains pending. The other observed RD entries were one downloaded and one provider error despite AIOS cache hints. See [the failure evidence and limits](source-aggregation-review.md#supported-one-line-formatter-footer). No whole-pack selection, media request, RD write or viewing report was used for diagnosis.

## Current cold-preparation fallback policy

The owner's later December 8 instruction supersedes the exact-file-only/no-URL-fallback policy: selected add-on series try a video-only RD pack, the requested file on any RD error (including pending/downloading/archives), then the URL listed on that same selected result. Movies skip the pack. New lookups retain that URL and validated headers privately; older cached handles need Reload. RD already reads torrent metadata before selection, so filtering the existing file list adds no metadata request on the healthy path. The current resolver also reuses the fresh post-selection inspection for link validation: two info reads for a new entry and one for a ready add-on entry; private links stay request-local, and independent resolution/renewal still reads fresh data. Cold strategies share the existing thirty-second budget and stop on cancellation or TED authorization/source/configuration changes. Active media keeps its chosen transport and byte pins; no different result/release is selected. Saved mappings keep their exact-file recovery. Automated protocol checks cover the chain; actual new-chain playback/seek/renewal remains owner acceptance after deployment. See [the implementation checkpoint](../IMPLEMENTATION.md#series-video-pack--exact-file--add-on-url-preparation--december-8).

## Original direct checks — before formatter changes

### Working trees, network and manifest

The current Mac/Devbox environment reached example.com (HTTP 200, 0.053 s) and Yeb over HTTPS. The manifest returned HTTP 200 in 0.957 s, advertising **2.38.1**, movie/series stream support and the `tt` prefix. Other resources/catalogs were not exercised. It had a 20-second/1-MiB bound; the four sequential source calls below each had a 45-second/4-MiB bound. No redirects, retries, rate-limit response or media-link request occurred. Published upstream v2.38.1 transformers were inspected, but the deployed image/patches were not independently verified.

### Normal Stremio stream lookups

| Request | HTTP | Results | Total time |
| --- | --- | --- | --- |
| `movie / tt0133093` | 200 | 16 | 2.101 s |
| `series / tt0903747:1:1` | 200 | 14 | 1.783 s |

All results had HTTPS URLs, filenames and positive video sizes, but no explicit torrent hashes/indexes, recognized hash-bearing Torrentio/Comet groups, required request headers or optional `streamData`. Only 13 movie/7 episode results had video hashes; the remaining ten lack that particular direct-file key but remain candidates for existing direct-URL playback. Hashes are not an admission requirement. These payloads did not expose the partial Knaben failure seen below.

### Basic-auth Search API lookups

The exact endpoint above was requested with only `type` and `id`, using the UUID read locally from the manifest plus the original password supplied outside chat. Both responses were HTTP 200 with `success: true`, `error: null`, `filtered: 0` and empty statistics. Movie: 16 results in 1.399 s; episode: 14 in 1.028 s. Both also returned **Knaben API error (403): Forbidden** in `data.errors`. This is partial upstream failure, not empty success or a demonstrated instance outage.

Result URL, filename/video-hash/size and generated binge-group multisets matched the normal responses. API hashes were valid on 16/16 movies and 13/14 episodes. Valid nonnegative file indexes were present on 3 movies and 7 episodes. Two additional ComeTorz episode indexes were **-1**, rejected by TED's current parser; five episode indexes were null. Filtering the two invalid entries would retain **16 movie/12 episode candidates**, including the Meteor episode with neither torrent nor video hash, which can use the existing direct-URL path without RD Direct Play. This is sample analysis, not implemented filtering or playback acceptance. No returned media URL was opened.

Movie add-on names were ComeTorz (3) and Meteor (13); episode names were ComeTorz (7), Meteor (5) and Torrentio (2). All results reported cached, unproxied Real-Debrid streams, with empty request/response-header maps and no populated archive/NZB/external-page/YouTube field. These provider labels and actual media types were not independently verified.

### Compatibility finding and evidence

Search API was the stronger identity/error representation in the original snapshot, before the owner added description hashes. The later ordinary-response retest above makes those available without that API. Missing hashes is not a compatibility blocker: direct-URL sources remain supported without RD Direct Play, and invalid entries can be filtered with diagnostics. `addon` is a display name rather than an original manifest/public-variant ID, which is also **not a blocker** under the owner's conditional future preference-reset decision. Generated groups use quality/release attributes; two original episode groups joined five different releases across add-ons. They cannot pin an exact release. A future AIOS preference identifier remains undecided. The current Stremio trial does not reset preferences.

Evidence directory: `.devbox/aiostreams-handoff-20261208-1KmyJC/direct-jHwNtZ/`. `manifest-report.json`, the four `*-report.json` request records and `comparison-report.json` are redacted. `*.private.json` contains raw responses/provider links and stays mode 0600 under a mode-0700 ignored directory; do not print or commit those files. The original manifest input remains protected; the temporary original-password file has been deleted. [The source review](source-aggregation-review.md#yeb-direct-tests-and-desired-failover) contains the fuller measured assessment.

## Remaining research and acceptance

The [Favorites/Recent review](source-aggregation-review.md#favorites-and-recent-storage-review--trial-and-later-design) reproduced the pre-fix cache defect with **1 pass / 2 failures**; that evidence remains in `preference-review-k8BeDK/`. The owner authorized only the scope fix and footer support. The fix derives movie/series/episode scope from the selected cached source handle, then matches scope plus key, preserving stored keys/API/cache formats. Three new Drift regressions pass within the **597-test** native TED suite, and analysis is clean. Uncached handles and late prior-profile responses cannot cause broad mutations. Stronger release-family identities and separate preference freshness remain proposals; do not implement them or reset current trial preferences.

1. Establish operator permission and effective limits for TED's shared server, background next-episode lookups and bounded bulk planning. Two successful title lookups do not establish that policy or sustained availability.
2. During later migration design, choose a new AIOS identifier for Favorites/Recent and define AIOS source controls. Reset all old shared stream preferences at migration; no upstream add-on provenance or old-key correspondence is needed. No identifier selection, configuration export, settings change or reset is requested during this research.
3. During migration implementation, filter invalid entries such as the two negative indexes with useful diagnostics and preserve valid results. Keep the hashless/video-hashless direct candidate through the existing URL path without RD Direct Play. Do not globally require `infoHash`/`videoHash`; retain existing media validation and exact-file rules where torrent identity is supplied.
4. Verify partial-failure/cancellation/retry and multi-instance release/file equivalence and credential fencing when separately authorized. Failover is not implemented and must retain a selected release/file; successful empty or usable partial results are not automatically an outage.
5. Playback, ranged seeking, link renewal, substantial offline download and provider side effects remain untested and outside these initial source-only requests. No owner history should be changed as test data.

Source lookup itself can trigger configured upstream resolution/pre-cache work; that effect was not audited. No direct RD, media, configuration or history request was made. Keep any further authorized requests bounded/sequential and stop after rate limits. No GUI operation, Docker/Colima start, DNS change, purchase, deployment, migration, independent Teddy mode or standalone tool is authorized by this handoff.

## Earlier restricted run

The previous ChatGPT Work executor was writable in TED but lacked usable outbound networking. The owner observed broader capabilities in a Codex chat; the successful direct requests above verify current access, not an OpenAI bug diagnosis.

- Yeb anonymous status requests failed local DNS with `ENOTFOUND` in both shell/Devbox and the JavaScript runtime.
- Independent `example.com` and `www.oracle.com` controls failed the same way.
- Direct manifest retrieval through the web service was also unavailable.
- The documented home-server SSH path was rejected with `Operation not permitted` before connection. Network restrictions were not changed.
- A CLI attempt with the actual manifest failed **before HTTP** at `2026-12-08T05:02:31Z`. Its redacted result remains at `.devbox/aiostreams-probes/probe-1a8R8M/report.json`. Standard stream calls were skipped after manifest failure; the Search API was skipped because its credentials were not supplied.
- That earlier run measured no successful manifest/stream/Search API response, provider readiness or playback. Its network restriction is superseded by this continuation's direct Yeb evidence. The owner's browser trouble reaching Viren/Midnight does not establish a global outage.

A standalone probe and three passing offline request/privacy tests were drafted, then **removed when the owner canceled that tool**. They are not a delivered workflow or live-integration evidence. Do not spend the next chat recreating them. The temporary redacted failure report is historical evidence only.

## Hosting findings to retain, not re-research by default

- ElfHosted public: documented source/type restrictions and terms excluding automated/bulk use. Disabling its optional Search API alone is not a technical blocker. Paid/private rules are separate and include household scope, bounded operational allowances and plan/proxy tradeoffs; details/primary links are in the hosting review.
- Candidates remain Yeb/ForTheWeak, Midnight, Kuu, Viren and ATBP. Yeb's two representative ordinary/API lookups now have direct evidence; operator permission for TED's shared workload and other hosts' actual capabilities remain unverified. ForTheWeak and Midnight's ForTheWeebs are different operators.
- Self-hosted AIOStreams: one container; SQLite supported; Redis optional for multiple replicas. Local API/add-on limits are tunable; upstream source/provider restrictions remain.
- Oracle: current checked documentation lists A1 equivalent to 2 OCPUs/12 GB, capacity constraints, idle reclamation and no Free Tier SLA. Upstream AIOStreams documents some Oracle/datacenter ranges blocked by Torrentio/strem.fun. No Oracle instance or assigned IP was tested.

## Delivery boundaries

Use Devbox for project tooling. Retain TED identity, RD exact-file ownership/selection, source pins, durable jobs, history and offline reports. Never silently change release after identified-source failure or extract hashes from private URL paths. No new dependency, general plug-in system, media-server bridge or Redis service is selected. Personal Stremio history remains independent.

The owner authorized the narrow trial code changes, commits/pushes in both repositories and monitoring their release workflows. Inspect current HEADs and status rather than assuming the earlier research-only tree. Preserve unrelated Teddy/player/UI work and release artifacts. No home-server deployment/restart, cloud provisioning, GUI action, preference reset or owner history mutation is authorized. Direct tests and local checks are recorded in the current checkpoint/evidence directory; hosted results are reported with the actual commit/run links after publication. Further migration or source-preference redesign still needs a separate owner decision.
