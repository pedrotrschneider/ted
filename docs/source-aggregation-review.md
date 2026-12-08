# AIOStreams source aggregation review

Reviewed December 8, 2026. The owner is trialing AIOStreams as their only Stremio add-on before deciding whether TED should use it exclusively; migration and hosting selection remain pending. This document supersedes the earlier proposal to replace both Stremio add-on discovery and Cinemeta with AIOStreams/AIOMetadata. [PROJECT](../PROJECT.md) is the product contract; [IMPLEMENTATION](../IMPLEMENTATION.md) records delivered behavior and evidence.

## Decision and recommendation

The owner subsequently authorized the narrow trial implementation: Favorite cache scope is fixed in Teddy, and TED parses/strips the versioned metadata footer through the existing Stremio integration. This does not select an AIOS-only migration, change preference matching, reset preferences or add instance failover. [IMPLEMENTATION](../IMPLEMENTATION.md) records current checks and limits.

Use AIOStreams as the owner's only Stremio add-on through the existing discovery integration for a trial first. The owner will decide afterward whether to replace TED's administrator Stremio discovery with an AIOS-only backend; that migration is deferred. Multiple primary/fallback instances remain desired for that possible later setup. Keep direct Cinemeta catalog/source identities, initial schedules and IMDb scores, TED's TMDb/TVDB enrichment, selected series layouts, artwork overrides and person workflows. Personal Stremio history links remain independent. Retire old discovery controls only if the replacement is later selected and implemented, preserving historical migrations and existing data.

The owner rejected AIOMetadata completely. It is not a selected dependency, fallback or deferred migration. Cinemeta and TED's existing TMDb/TVDB integrations remain authoritative in their current roles.

The owner subsequently approved resetting **all shared stream Favorites/Recent at the future AIOS-only migration**. Original add-on provenance and correspondence to old preference keys are not migration requirements. Design a new AIOS identifier for those preferences later; none is selected here. This reset concerns stream preferences, preserving viewing history, accounts, mappings, downloads and selected release/file pins. No reset is performed during research.

The owner also confirmed that invalid source entries can be filtered and hashless sources remain supported through TED/Teddy's existing direct-URL path, without RD Direct Play. Neither negative-index entries elsewhere in a response nor a valid source missing both torrent/video hashes blocks migration. Preserve diagnostics for filtered entries; do not request globally mandatory hashes or silently discard valid direct sources.

The owner chose public-instance testing before self-hosting, starting with their Yeb/ForTheWeak configuration. External placement preserves the home-outage goal; Oracle/private hosting remain alternatives if public trials are unsuitable. See [hosting options](aiostreams-hosting-options.md) for the public probe, Oracle assessment and evidence limits. The future independent Teddy mode remains context only. No subscription, deployed integration, new dependency or additional media backend is selected.

| Responsibility | Current implementation | Possible later target |
| --- | --- | --- |
| Add-on source discovery | Shared administrator Stremio account and its installed add-ons | Administrator-managed AIOStreams primary/fallback instances, queried by TED |
| Canonical catalog and source episode IDs | Direct Cinemeta | Retained |
| Descriptions, artwork, cast, people and selected series layout | TED TMDb/TVDB adapters and stored overrides | Retained |
| Local copies, RD mapping, exact-file selection, delivery and downloads | TED workflows and persistence | Retained |
| Personal external watched flags | Independent personal Stremio connections | Retained, independent of source aggregation |

AIOStreams' use of Stremio-compatible resource formats does not require keeping a Stremio account for discovery. Removing the account-based integration does not mean removing every third-party protocol name or rewriting persisted identifiers containing `stremio`.

## Stream lookup is separate from catalog search

Cinemeta continues to handle title search, discovery and canonical IDs. TED then requests sources for a known movie/episode. There are two potential AIOStreams integration routes: the ordinary Stremio `stream` resource already understood by TED's protocol adapter, or AIOStreams' optional `GET /api/v1/search` endpoint. Despite its name, that endpoint accepts media type/ID and returns streams; it does not search the catalog by title. Both routes return JSON and use AIOStreams' stream-processing pipeline [A1].

The optional endpoint provides normalized result fields and a separate per-source error envelope, which may simplify some adapter work. Its availability is **not a mandatory migration or hosting requirement**. The normal stream resource remains a valid candidate. Whichever route is chosen must preserve supplied torrent/file identity, required headers and TED's failure/cancellation rules, retaining direct-URL support when torrent identity is absent. Original upstream add-on provenance is not required under the owner's reset decision. API fields can be null; enabling the endpoint does not establish that those contracts work.

In the original Yeb snapshot, the Search API preserved hashes absent from ordinary fields and exposed a partial failure. The owner's later formatter now exports available hashes through an explicit description footer, making the ordinary resource useful for the existing Stremio trial without Search API credentials. The API still offers structured identity/error fields; no transport decision or migration is selected from this comparison.

The earlier review overstated disabled Search API access as a technical hosting blocker. That is corrected here. Compare actual stream-response data and permitted workload before choosing the transport; do not confuse Cinemeta text search with source lookup by ID.

## ElfHosted: public versus private

These are vendor-published conditions checked on the review date, not measurements of a configured subscription.

| Feature | Free public instance | Private instance | TED consequence |
| --- | --- | --- | --- |
| Optional AIOStreams Search API | Disabled | Enabled | This integration route is unavailable publicly; it does not by itself rule out the normal Stremio stream resource [E1, A1] |
| Torrentio | Disabled | Enabled according to upstream deployment guidance | Public source coverage differs materially [E1, A2] |
| Plain HTTP stream results | Disabled | Configurable | Public excludes TED's possible direct-HTTP source path [E1] |
| P2P stream results | Disabled | Disabled initially; configurable | Raw torrent discovery and actual P2P playback are separate; TED must still resolve eligible hashes through RD [E1] |
| Link bound to lookup connection | Yes | No | Public links need the same lookup/fetch egress; TED already relays media, so device IP alone is not the issue [E1] |
| Per-configuration connection cap | Yes | None at add-on level | Private still has host/provider/resource constraints [E1] |
| Add-ons per public configuration | 20 | Instance settings require verification | Public cap is documented; do not assume a private numeric cap [E3] |

The public service's terms exclude automated and bulk use and provide no uptime commitment or private-customer support [E2]. TED's prefetch, retry and per-episode bulk source planning make public use a poor fit even if a Stremio resource endpoint returns a successful response. Using a supported alternative protocol is legitimate when the host permits the workload; it does not override published usage restrictions.

The disabled API is **stream lookup for a known movie/episode**, not Cinemeta text search. Its absence alone does not establish that TED cannot integrate. Jellyfin integration being disabled on public instances is also irrelevant to TED's native architecture; no Jellyfin compatibility layer is needed.

### Rate allowances and workload

ElfHosted's operational guide lists a public burst allowance of 100 lookups refilling at one per minute, and a private allowance of 1,000 refilling at ten per minute, per internet connection [E4]. A stream-list request for one movie/episode counts as a lookup, not one video transfer; aggregating add-ons inside AIOStreams reduces the number of outer calls.

TED's server egress would therefore concentrate its users' requests into one allowance if this policy applies to the selected API route. The exact private endpoint's enforcement still needs checking: some store copy says no rate limits, which conflicts with the operational table. Treat private service as bounded until verified, rather than promising unlimited API throughput.

Ordinary household playback should be much less demanding than repeated uncached season planning. A private bucket can absorb a substantial burst, while sustained processing above its refill rate eventually exhausts it. Existing source-result caching helps, but does not authorize using stale results as current playback credentials. Prefetch must deduplicate concurrent requests, respect cancellation/configuration generations, back off on host/upstream errors and retain useful partial-failure diagnostics. A host limit and an individual add-on/debrid-provider limit are separate.

### Paid plans and RD routing

Prices below are advertised monthly USD rates on December 8, excluding any checkout-specific taxes or optional upgrades. The listed plans advertise a seven-day trial with a $1 signup fee. No plan was purchased.

| Offering | Advertised monthly price | Fit and caveat |
| --- | --- | --- |
| AIOStreams Core | $6 | Private aggregation without a proxy; explicitly marketed as excluding RD [E5] |
| AIOStreams with StremThru | $9 | Private aggregator plus a proxy, preset to use that proxy; bring provider accounts [E6] |
| AIOStreams with MediaFlow Proxy | $9 | Another proxy bundle; same need to verify byte path and effective limits [E7] |
| AIOStreams with Debridge | $9; $12 for new subscriptions from January 1, 2027 | Bundled provider accounts and orchestration expand beyond this migration; pre-change active subscriptions retain $9 [E8] |

**Do not assume Core is supported for TED's current RD account.** Its product page explicitly says it is not for RD, explaining the usual multi-IP streaming problem [E5]. TED already fetches RD media through the home server rather than letting each Teddy device fetch a provider URL. That changes the technical situation: a configuration returning only source identities, without hosted RD resolution or media proxying, might fit the desired architecture. It still needs confirmation from ElfHosted that this use is supported and an actual configured API trial. No hosted RD calls should be introduced on the assumption they cannot affect concurrent use from TED's existing egress.

The preferred boundary is AIOStreams for discovery and TED for RD resolution, exact-file selection, link renewal and media transfer. This avoids buying a hosted media proxy that TED does not otherwise need. A private instance can make raw stream types configurable, but source identities must actually survive filtering and output. Enabling torrent results for discovery is not permission for TED or AIOStreams to start local P2P fetching. Check the deployed version's settings and effects.

If using a hosted media URL instead, model the complete provider-to-host-to-TED-to-device path. StremThru's standalone product advertises 128 Mbps base proxy bandwidth [E9]; verify the included bundle's allocation and any booster ceiling rather than generalizing this number to Debridge or every plan. Multiple high-bitrate 4K streams and offline downloads can contend for that bandwidth. A proxy bundle may be easy for conventional clients but adds an unnecessary delivery dependency for identified torrents if TED can resolve them itself.

Debridge is not a drop-in replacement for TED's RD inventory and exact-file workflows. Its documentation describes cached/provider routing and directs uncached torrent management and broader download tooling to direct providers [E10]. Bundled TorBox/Usenet access does not add those backends to TED, and automatic routing must not silently choose another release after an identified source fails. Keep existing RD originals, selections and mappings.

### Other operational constraints

- **Household scope:** ElfHosted's acceptable-use policy applies to paid and free services and limits ordinary use to a personal household. Hosting a service for others requires written authorization [E11]. A private instance's missing connection cap does not grant unrestricted server-wide redistribution. If TED users extend beyond that scope, settle this with the host before relying on it.
- **Host custody and updates:** a hosted aggregator processes requested title IDs and configured upstream credentials. Keep the AIOStreams endpoint secret server-side, retain exportable configuration and review secret handling. Managed updates reduce maintenance but require checking the deployed API/version after changes; private hosting is not an immutable API contract.
- **Region and latency:** ElfHosted advertises EU or US placement [E12]. No Brazil-to-instance lookup or media latency was measured. Discovery-only traffic has different bandwidth consequences from relaying every media byte overseas.
- **Upstream availability:** private hosting does not remove add-on outages, missing releases, provider restrictions or provider credentials. AIOStreams adds a common dependency for fresh source lookup; validated local copies and existing usable mappings must remain independent where their contracts allow it.

## Implementation boundary and effort

The existing separation between the shared discovery connection and personal history makes the narrower migration feasible. Relevant code is [add-on provider ownership](../internal/addons/provider.go), [source protocol](../internal/addons/protocol.go), [lookup/playback](../internal/addons/playback.go), [HTTP source delivery](../internal/addons/http.go), [source preferences](../internal/addons/preferences.go), [server add-on controls](../internal/httpapi/addon_account.go), [native source routes](../internal/httpapi/native_addons.go), [Stremio add-on transport](../internal/stremio/addons.go), [Cinemeta](../internal/cinemeta) and [metadata](../internal/metadata).

Use a small named HTTP adapter rather than introducing a plug-in framework. First compare the normal Stremio stream resource with the optional AIOStreams-specific endpoint; reusing TED's current protocol is a valid approach. The optional API exposes nullable hash/file index, URL, headers and generated binge-group information; `addon` is a display name [A3]. Its field list does not prove every configured source supplies usable release/file identity. Existing preference keys will be reset, so original manifest-ID correspondence is not a blocker.

Work remaining:

1. Configure one endpoint and validate real results for representative movies, episodes and multi-file packs. Establish exact release/file identity and the effect of host filters/formatting/deduplication; original add-on identity is not required.
2. Add endpoint/configuration storage and bounded authenticated requests; fence lookup, preparation and renewal across endpoint changes. Preserve partial failures, cancellation and secret redaction. Replace account-based discovery rather than keeping dual active discovery paths.
3. Preserve torrent-first identification and exact RD file behavior. Filter invalid entries with useful diagnostics and retain valid direct HTTP results without hashes. Reject unsupported stream types and host status/error videos; a successful link/HTTP status is not media validation. Do not require `infoHash`/`videoHash` globally or fall back to a URL after identified-release failure.
4. Reset all old shared stream Favorites/Recent at migration. Design a new AIOS preference identifier and replacement source controls during later work; do not require mapping old add-on/variant keys. Keep preference matching distinct from exact release/file pinning.
5. Update source UI/settings and necessary native DTOs, caches and bulk planning. Verify favorites, qualified-viewing Recent, automatic next-episode selection, offline reports and configuration replacement without history loss. Preserve stable payload/storage values unless a versioned contract change is necessary.
6. Remove obsolete discovery authentication and active UI/worker dependencies. Retain personal Stremio polling/outgoing flags, credentials in their proper scope, historical migrations and recovery data. Update runnable docs only when the actual runtime changes.

Earlier planning allowance for a single compatible endpoint was approximately **7–12 focused engineering days**, including relevant behavior/race/native checks and representative integration acceptance. That estimate predates the preference-reset decision and newly requested multiple-instance fallback; it is not revised here. Fallback error eligibility, endpoint/credential fencing, release equivalence and the new preference identifier remain unestimated. Keeping Cinemeta avoids a separate catalog/episode/history migration.

## Yeb direct tests and desired failover

### Working trees, network and manifest

Direct tests ran December 8, 2026, at `05:11–05:12 UTC` (`02:11–02:12 America/Sao_Paulo`) from the owner's Mac using Devbox Node HTTPS. TED HEAD was `6cff8a1336e6322b04d54be0e833b2a1693a68af`, with the existing research documentation edits; Teddy HEAD was `39f8efeaab365da1321efa25691a514ae995d980`, with a clean tree. The independent example.com control returned HTTP 200 in 0.053 s. This supersedes the earlier executor's DNS restriction for this run; it does not diagnose other public hosts.

The protected manifest was read locally without printing its URL. The UUID came from that path; the owner entered the original password through a hidden Terminal prompt into a mode-0600 ignored file. Basic authentication was constructed in memory, and the temporary password file was removed after the two API requests. The encrypted manifest token was never used as the original password.

The manifest returned HTTP 200 in 0.957 s and advertised **2.38.1**, with `movie`/`series` stream support and the `tt` prefix. Its other advertised resources were not exercised. The request had a 20-second/1-MiB bound. Each of the four sequential source requests had a 45-second/4-MiB bound, no retry and no redirect following. All five Yeb responses were valid JSON; none returned 429 or a Retry-After header. These are individual request timings, not an availability or performance benchmark.

### Normal Stremio stream lookups

| Media | Canonical ID | HTTP | Results | Total time |
| --- | --- | --- | --- | --- |
| The Matrix | `movie / tt0133093` | 200 | 16 | 2.101 s |
| Breaking Bad S1E1 | `series / tt0903747:1:1` | 200 | 14 | 1.783 s |

All 30 results contained an HTTPS URL, filename and positive video size. None supplied top-level `infoHash`/`fileIdx`, recognized Torrentio/Comet hash-bearing binge groups, required request headers or optional `streamData`. Video hashes appeared in 13/16 movie and 7/14 episode results, allowing TED's current filename/video-hash/size release key for those 20 results only. The remaining ten lack that particular key but remain candidates for the existing direct-URL path; hashes are not an admission requirement. The payloads contained only `streams`; they did not expose the Knaben error found through the API. Human-readable descriptions included source names, but those are not structured manifest/variant identities.

### Authenticated Search API lookups

`GET https://aiostreams.fortheweak.cloud/api/v1/search` used only `type` and `id` query parameters and Basic `uuid:original-password` authentication, with no `requiredFields` filtering or `format` override [A1].

| Media | HTTP / envelope | Results | Valid 40-hex infoHash | Valid nonnegative fileIdx | Total time |
| --- | --- | --- | --- | --- | --- |
| The Matrix | 200 / `success: true` | 16 | 16 | 3 | 1.399 s |
| Breaking Bad S1E1 | 200 / `success: true` | 14 | 13 | 7 | 1.028 s |

Both envelopes had `filtered: 0`, `error: null`, empty statistics and one partial-source error: **Knaben API error (403): Forbidden**. This is usable partial success, not complete source coverage or an instance outage. The filename/video-hash/size, URL and generated binge-group multisets matched the corresponding ordinary response exactly; no returned URL was opened.

Movie provenance was ComeTorz (3) and Meteor (13); episode provenance was ComeTorz (7), Meteor (5) and Torrentio (2). All results reported `type: debrid`, `service: realdebrid`, `cached: true`, `proxied: false`; these labels were not verified against RD. All request/response-header maps were empty, and no archive, NZB, external-page or YouTube field was populated. URL syntax/suffix checks found no HLS/DASH/archive suffix, but did not inspect media bytes.

### Source compatibility and unresolved boundaries

- Two ComeTorz episode results supplied **`fileIdx: -1`**. Seven episode results had valid indexes; five had null indexes. TED's current parser rejects a supplied negative index. The owner approved filtering invalid entries with useful diagnostics rather than rejecting the lookup. Applying that criterion to the saved sample retains **16 movie and 12 episode candidates**; filtering is not implemented here.
- The one hashless Meteor episode result also lacked `videoHash`. It remains an eligible direct-URL candidate without RD Direct Play, consistent with existing support; it is not a migration blocker or a reason to require hashes globally. Supplied hashes still take priority, and identified-release failure must not silently switch to its URL. Hash-bearing results without an index still use TED's existing exact-file validation; no RD selection or preparation was performed.
- `addon` preserved display names, not original manifest IDs/public variants; the matching published transformer assigns `stream.addon.name` [A4]. **This is not a migration blocker:** the owner does not require upstream add-on provenance and approved resetting all old stream Favorites/Recent.
- Generated groups were quality/release-attribute groups, not torrent identities. Two episode groups covered five different releases across different add-ons; each group contained distinct hashes and filenames. Do not use these groups to pin a selected release. Their suitability for the future AIOS preference identifier remains a later design question; the generator is configuration-dependent [A5].
- In this original snapshot, Search API provided the stronger identity/error representation. The later formatter retest below exposes hashes on the ordinary route too. Optional `streamData` was not returned to `TED-AIOStreams-Research/1.0`; the matching published transformer exposes top-level hash/index only for P2P and makes richer `streamData` optional [A6]. No local P2P operation is approved.

Redacted request/comparison reports are in `.devbox/aiostreams-handoff-20261208-1KmyJC/direct-jHwNtZ/`; private raw responses containing provider URLs are retained there with mode 0600 under a mode-0700 ignored directory. [The continuation handoff](aiostreams-handoff.md) records the secure input location and remaining work. The canceled standalone utility remains removed; these were direct bounded requests, with no application integration.

Desired failover remains an ordered list of independently configured AIOStreams instances for source-lookup availability. It is not implemented and cannot choose another release after selection failure. Empty success is not an outage; this observed partial success is not proof of outage either. Error eligibility, endpoint/configuration equivalence, exact release/file matching and credential/generation fencing remain unverified.

## Owner formatter retest and current Stremio trial

At `06:33–06:34 UTC` on December 8, four new sequential bounded GETs fetched the protected manifest and ordinary stream resources for The Matrix, Breaking Bad S1E1 and S1E2. The manifest still advertised **2.38.1** (HTTP 200, 0.841 s). Each stream request used a 45-second/4-MiB cap; manifest used 20 seconds/1 MiB. No retry, redirect, Search API credential, RD request, media URL or history route was used.

| Ordinary stream request | HTTP | Results | Final description `hash:<40-hex>` | Name begins `⚡` | Has bingeGroup | Total time |
| --- | --- | --- | --- | --- | --- | --- |
| `movie / tt0133093` | 200 | 13 | 13 | 13 | 13 | 3.805 s |
| `series / tt0903747:1:1` | 200 | 15 | 14 | 15 | 15 | 1.999 s |
| `series / tt0903747:1:2` | 200 | 15 | 14 | 15 | 15 | 2.749 s |

The actual fields were `name` and `description`, not a separate `title`. Example redacted forms were `⚡💎 4K UHD` and final line `hash:[40-hex]`. All **25** footer hashes whose filename/size/video-hash tuple uniquely matched an earlier structured API result matched that result's torrent hash, with zero conflicts. Two other S1E1 footer hashes lacked a unique earlier comparison; their syntax is valid, not independently proven against a fresh API lookup. One result per episode had a lightning prefix but no hash footer, and remains a direct-URL candidate.

All 15 S1E2 results had a binge group already present in S1E1; 11 distinct groups were shared. Thirteen S1E2 results shared a footer torrent hash with S1E1 but had a different filename, consistent with episode files within packs. Three shared groups had multiple results on at least one side, so group matching is not exact release/file identity. This validates available continuity data, not automatic-next playback or cross-season behavior.

At retest, [source parsing](../internal/addons/protocol.go) already preserved generic `behaviorHints.bingeGroup` and [source delivery](../internal/addons/store.go) exposed opaque scoped keys. The subsequent narrow implementation now reads the versioned footer, preserves explicit `infoHash` precedence and uses validated footer hashes with existing RD exact-file workflows. The scoped lightning prefix is a fallback only for unknown Real-Debrid/debrid cache status; explicit false wins. Private media URLs and emoji never supply torrent identity.

The owner proposed using `⚡` for the green **RD Direct Play** indication when the configuration reports the source cached. Treat that as provider-reported presentation data, separate from choosing the media transport. **In RD Account** still requires the existing [inventory ready-file check](../internal/realdebrid/addon_source.go), which uses the torrent hash plus exact file identity and selected readiness. AIO caching alone must not set account ownership/readiness. The hashless cached candidate stays on the direct-URL path.

These retest records predate implementation: `.devbox/aiostreams-handoff-20261208-1KmyJC/markers-46OTmF/*-report.json`; raw provider-URL responses remain private and ignored. The owner later authorized parser/badge support and the cache scope fix within the Stremio trial. Full migration, source matching redesign, preference resets and configuration changes remain deferred. Current implementation evidence is `.devbox/aiostreams-handoff-20261208-1KmyJC/implementation-coxorQ/`.

### Trial field sufficiency — code review

The owner's formatter-field inventory was checked against current parsing, RD selection and badge delivery. The current description hash and lightning prefix provide the missing input for the proposed narrow trial support; no additional formatter field is required. All 43 saved ordinary results already have structured filenames, positive integer byte sizes and binge groups. TED's existing RD matcher accepts a missing file index and requires a unique filename match plus exact bytes when supplied. A hash alone does not prove that a particular episode is selected/ready in the account.

Expected integration: validated footer hash plus existing file hints feeds RD-direct preparation and the exact selected-ready-file check for In RD Account; the lightning prefix supplies the owner's proposed cache/green-badge hint; existing generic binge groups supply current grouping/continuity. The cached hashless candidate remains on its direct-URL path. Presentation hints never invent hash identity or choose transport.

Optional description exports worth adding are **`service.id`** and **`service.cached`**, which make Real-Debrid/cache meaning explicit instead of depending on title decoration; null cache status remains unknown. **`stream.type`** is an optional aid to unsupported-type filtering. Filename/size need no duplicate export while the current `behaviorHints` remain. The other quality/audio/release/metadata fields are not needed to enable these trial features, and this does not select a new metadata authority or future preference identifier.

This field review established data sufficiency, not end-to-end acceptance. The parser/badge integration has since been implemented, while actual owner RD playback/renewal and next-episode behavior remain pending. No new requests were made for this field review. Redacted counts are `markers-46OTmF/trial-fields-review.json` under the protected evidence directory above.

### Supported one-line formatter footer

This expression follows the published [v2.38.1 formatter reference](https://github.com/Viren070/AIOStreams/blob/v2.38.1/packages/docs/content/docs/reference/custom-formatter.mdx). It exports a version marker, service, three-state cached flag, stream type, three-state proxied flag and optional torrent hash. Filename/byte size/binge groups continue using their existing structured hints. TED now parses and removes this exact final-line protocol before source descriptions are persisted/sent. The owner applies the formatter configuration; this work does not modify their instance.

```text
[TED-AIOS:1]|service:{service.id::default('unknown')}|cached:{service.cached["true"||"false"||"unknown"]}|type:{stream.type::default('unknown')}|proxied:{stream.proxied["true"||"false"||"unknown"]}{?|hash:{stream.infoHash}?}
```

The hash suffix is optional: a missing hash must not remove cache/service/type data for a valid direct-URL result. Boolean third branches distinguish missing from false. The parser also accepts an omitted proxied field. Only the reserved versioned final line is recognized; the earlier hash-only draft was never an implemented protocol. Fresh bounded lookups at `07:21 UTC` returned HTTP 200 and the versioned footer on all **13 movie / 15 episode** results, with service/cached/type/proxied and optional hash fields. No live formatter preview, configuration write, RD/media call or history mutation occurred.

The owner's later failed trial on TED **0.3.11** exposed a distinction between discovery sizes and verified file sizes. TED's uploaded Android 0.3.24 logs contain four failed Office S6E11 attempts: two `source_selection_required`, two `rd_source_pending`. A new bounded ordinary lookup returned six results, all with the versioned footer and five with hashes. Read-only TED inventory details show unique matching hashes/filenames for the two rejected packs, but their AIOS byte hints differ from RD: **5,787,468,431 / 5,782,653,875** and **582,861,455 / 582,859,369** respectively. The published [v2.38.1 parser](https://github.com/Viren070/AIOStreams/blob/v2.38.1/packages/core/src/parser/streams.ts) can derive sizes from description text; the Stremio transformer exposes that value as `behaviorHints.videoSize`.

For recognized AIOS sources with filenames, discovery now matches the unique named file inside the supplied torrent/hash and any supplied index, then retains RD's exact path/bytes through preparation and renewal. Ordinary source checks, unnamed-file checks and verified RD pins stay strict. Empty file lists during magnet conversion remain pending rather than falsely indicating a changed file; durable ownership allows a later retry without another add. No whole-pack selection or URL fallback is introduced. The other two observed RD entries were one downloaded exact episode and one provider `error`; AIOS `cached:true` does not establish present RD readiness. Evidence is `.devbox/aiostreams-handoff-20261208-1KmyJC/playback-xoozxcf3/`. Inspection opened no playback URLs, added/selected no RD torrent and reported no viewing. Owner playback after deployment remains unverified.

The later owner-approved cold-preparation policy uses a video-only RD pack for series, then exact-file recovery for any RD error, then the selected result's own listed URL. Movies start at exact-file selection. This supersedes the earlier exact-file-only/no-URL-fallback direction; it does not change the selected result or the identity/byte pins of an already playing file. URL/headers remain private, and an old cached handle needs Reload to capture them. The existing pre-selection torrent-info response supplies the video IDs without another healthy-path request. See [current requirements](../PROJECT.md#source-identity-and-rd) and [the implementation checkpoint](../IMPLEMENTATION.md#series-video-pack--exact-file--add-on-url-preparation--december-8). The earlier size correction alone introduced neither video-pack selection nor URL fallback; live agent diagnostics above remained read-only.

## Favorites and Recent storage review — trial and later design

This review inspected TED `6cff8a1336e6322b04d54be0e833b2a1693a68af` and Teddy `18ca0acec6e9cced9b7f52de72728abfa16fb034` without changing application code or stored preferences. The recommendations below are proposals, not adopted migration requirements.

### Current persistence and matching

- PostgreSQL owns server-wide preferences shared by signed-in users. [`native_favorite_sources`](../internal/database/migrations/00033_shared_sources.sql) stores `(scope, favorite_key, updated_at)`; `native_recent_sources` stores `(scope, source_key, last_used_at, event_id)`. Despite the Recent column name, it stores the **same preference key** used by Favorites, not the exact file source key.
- [`sharedKeys`](../internal/addons/preferences.go) derives the preference key from manifest ID plus binge group, or manifest ID plus stream name when no group exists. Scope is stored separately: movie, whole series for grouped episodes, or exact episode without a group. Private configuration/media URLs, credentials, cache status and descriptions are not inputs to the preference key. With a group present, changing the footer, title decoration or adding a parsed torrent hash does not change the existing preference key.
- Favorites are explicit persistent additions/removals; current ordering is oldest saved first. [`RecordStarted`](../internal/sourceprefs/recent.go) records Recent only through accepted qualified viewing, preserving original offline/live event chronology. It serializes each scope using a PostgreSQL advisory transaction lock, updates only for a newer timestamp and retains three distinct preference groups. Session/download preparation does not count. Existing tests cover cross-account grouping, rollback, duplicate reports and concurrent Recent rotation; those PostgreSQL tests were inspected, not run in this review.
- Exact source identity remains separate: `Source.ReleaseKey()` uses torrent hash/file hints or direct-file identity for renewal/deduplication. Teddy also stores an independent per-device remembered season source using add-on/binge keys; that is not a shared Favorite or Recent record.

### Native cache scope bug — reproduced and fixed

Before the fix, [`TedSourceCache.favorite`](../../teddy/lib/ted/ted_source_cache.dart) updated all cached titles by a bare key, while the server correctly used `(media scope, preference key)`. It now resolves the selected cached source handle to the existing movie/series/episode scope and matches both scope and key. [`TedClient.setSourceFavorite`](../../teddy/lib/ted/ted_client.dart) passes that handle and fences a late result to its original profile context. No new API field, stored-key change or preference reset is needed.

The original three headless tests on the pre-fix cache produced **1 pass / 2 failures**, reproducing cross-title stars; that evidence remains `.devbox/aiostreams-handoff-20261208-1KmyJC/preference-review-k8BeDK/`. The committed fix has three real Drift regressions covering scoped favorite/unfavorite propagation and profile isolation, ungrouped exact-episode scope, and uncached-handle safety. All pass within the **597-test** native TED suite; analysis is clean. No assertion was relaxed. Current logs are in `implementation-coxorQ/` under the same protected parent directory.

The first native attempt stopped before tests because it lacked Teddy's documented child Apple SDK selection; that failure log is retained. The actual three-case run sourced `scripts/teddy-apple-env.sh optional` inside Devbox before `flutter test --no-pub`. There was no GUI use, global Xcode change, PostgreSQL/Docker start or owner data access.

### AIO-specific implications

The saved owner-formatted sample has 13 movie results/13 groups, S1E1 15/12 and S1E2 15/11. S1E1 contains one group with three distinct hashes and another with two; three group strings are shared by the sampled movie and series. This makes both broad within-title matching and the cache scope defect concrete for this configuration. Multiple hashes in a group are not inherently wrong: the current preference means a **release family**, not one exact torrent. Generic quality groups may nevertheless include variants the owner would prefer to distinguish.

The no-group stream-name fallback is sensitive to formatter/name changes and can merge different releases with the same label. For AIOS-only migration, an opaque manifest-derived key can also change when a new configuration/instance changes its manifest ID. Neither is a reason to require original upstream add-on provenance; the owner already approved resetting old preferences only if the later migration occurs.

### Recommended improvements

1. **Media scope is now fixed.** The selected cached source handle provides the existing preference scope, preserving current server records and cache format. Grouped series propagation stays intact while unrelated titles remain isolated. Uncached handles cannot trigger broad key-only changes.
2. **Keep separate exact-source and preference identities.** Hash + exact file remains the playback/download pin. A Favorite/Recent family should be a versioned, media-scoped match descriptor. Record enough structured data to explain/recompute its key; avoid using display text, temporary URLs, lightning/cache state, result position or proxy state as identity.
3. **Keep current binge-group behavior for the trial unless the owner selects a stronger rule.** A later AIO family descriptor could use release group, resolution, quality and encode, with visual tags/edition/languages where those distinctions are desired. Missing data must not collapse everything into a guessed family. Retain the last exact release/pack as an additional matching hint rather than making torrent hash the only cross-episode preference key: single-episode torrents and different season packs have different hashes. Resolve ambiguity through existing unique-match/manual-selection rules, without changing a pinned release after failure. No new family schema or formatter fields are adopted by this review.
4. **Refresh preferences separately from the 12-hour source-result cache.** Current DTO caching also retains Favorite/Recent flags; local Favorite toggles update only the active device/account cache, and playback/other-user changes need fresh server data to appear. A small preference revision/overlay refresh on source access could update shared stars/ranks without making another upstream stream lookup. No new polling framework or library is proposed.

Shared scope, three-Recent retention, qualification, original timestamps, replay/transaction rules and private source handling remain. The owner authorized and received only the cache scope fix and footer support. Recommendations 2–4 remain deferred; there is no preference reset or database migration.

## Evidence required before rollout

An appropriate private endpoint should demonstrate:

- Authenticated stream lookup through the chosen supported protocol, with actual host settings, useful failures, effective rate allowances and source coverage; no assumption that defaults match upstream documentation or that the optional Search API is required.
- Stable movie/episode and release/file identity, season-pack exact-file selection, the explicit old-stream-preference reset, and newly designed AIOS Favorites/Recent matching. Original add-on/variant correspondence is not required.
- Cancellation, retries, overlapping lookups and endpoint replacement without stale work publishing; retained mappings and personal history survive disconnection.
- Actual playback, forward/backward ranged seeks, link expiry/renewal, pause/resume and a substantial offline download. If the host transfers bytes, measure aggregate concurrent traffic and provider egress behavior with TED's other RD operations.
- Representative bulk episode planning and next-episode prefetch under realistic source/provider failures, without mutating owner history as test data.

The representative source lookups pass, with documented partial failure/identity limits, and the owner authorized narrow footer/cache implementation plus commits/pushes and CI monitoring. Operator permission for TED's shared/background/bulk workload, quotas, a new AIOS preference identity, failover and actual owner media behavior remain pending. Existing RD file rules are preserved and covered by isolated behavior/race checks; that is not owner playback acceptance. No GUI operation, purchase, deployment or preference reset occurred. There were no direct RD/media/configuration/history requests; configured lookup resolution/pre-cache effects were not audited. Existing unrelated work is preserved.

The earlier executor failed DNS before HTTP. This run establishes working outbound access in the current environment, not a verified OpenAI platform diagnosis.

## Primary references

All links were checked December 8, 2026. Upstream main/dev documentation may be ahead of a deployed instance; vendor restrictions and prices can change.

- [A1 — AIOStreams stream-search API](https://aiostreams.org/apis/search/)
- [A2 — AIOStreams deployment and private hosting](https://aiostreams.org/getting-started/deployment/)
- [A3 — AIOStreams API result transformer](https://github.com/Viren070/AIOStreams/blob/main/packages/core/src/transformers/api.ts)
- [A4 — Published v2.38.1 API result transformer](https://github.com/Viren070/AIOStreams/blob/v2.38.1/packages/core/src/transformers/api.ts)
- [A5 — Published v2.38.1 binge-group generator](https://github.com/Viren070/AIOStreams/blob/v2.38.1/packages/core/src/transformers/utils.ts)
- [A6 — Published v2.38.1 Stremio transformer](https://github.com/Viren070/AIOStreams/blob/v2.38.1/packages/core/src/transformers/stremio.ts)
- [E1 — ElfHosted public feature restrictions and error messages](https://docs.elfhosted.com/stremio-addons/guide/public-addon-messages/)
- [E2 — ElfHosted public-instance conditions](https://docs.elfhosted.com/legal/public-instances/)
- [E3 — ElfHosted AIOStreams instance comparison](https://docs.elfhosted.com/stremio-addons/guide/aiostreams-instances/)
- [E4 — ElfHosted operational rate limits](https://docs.elfhosted.com/stremio-addons/guide/rate-limits/)
- [E5 — AIOStreams Core](https://store.elfhosted.com/product/aiostreams-core/)
- [E6 — AIOStreams with StremThru](https://store.elfhosted.com/product/aiostreams-stremthru/)
- [E7 — AIOStreams with MediaFlow Proxy](https://store.elfhosted.com/product/aiostreams-mediaflowproxy/)
- [E8 — AIOStreams with Debridge](https://store.elfhosted.com/product/aiostreams/)
- [E9 — StremThru bandwidth specification](https://store.elfhosted.com/product/stremthru/)
- [E10 — Debridge capabilities and limits](https://store.elfhosted.com/debridge/)
- [E11 — ElfHosted acceptable-use policy](https://docs.elfhosted.com/legal/acceptable-use/)
- [E12 — Private hosting settings, backups and regions](https://docs.elfhosted.com/stremio-addons/guide/private-aiostreams-hosting-compared/)
