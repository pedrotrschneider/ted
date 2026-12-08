# AIOStreams source aggregation review

Reviewed December 8, 2026. Owner-selected direction; implementation and hosting selection remain pending. This document supersedes the earlier proposal to replace both Stremio add-on discovery and Cinemeta with AIOStreams/AIOMetadata. [PROJECT](../PROJECT.md) is the product contract; [IMPLEMENTATION](../IMPLEMENTATION.md) records delivered behavior and evidence.

## Decision and recommendation

Use one administrator-managed AIOStreams configuration as TED's upstream add-on source aggregator. Keep Cinemeta directly for the canonical catalog, source identities, initial schedules and IMDb scores. Retain TED's direct TMDb/TVDB enrichment, selected series layouts, artwork overrides and person workflows. Keep personal Stremio links for two-way watched flags. Remove the old administrator Stremio discovery connection and its controls when the replacement is ready; preserve historical migrations and existing data.

The owner rejected AIOMetadata completely. It is not a selected dependency, fallback or deferred migration. Cinemeta and TED's existing TMDb/TVDB integrations remain authoritative in their current roles.

The owner's home-outage scenario makes external placement preferable to hosting AIOStreams only on TED's home server. Self-hosting on a VPS retains control of the API, limits and source policy while avoiding that shared outage. Oracle Always Free is a candidate, subject to capacity/reclamation and actual source-IP validation; public/private managed hosts remain alternatives. See [hosting options](aiostreams-hosting-options.md) for the Oracle assessment, public shortlist and verification limits. The future independent Teddy mode is context only, not designed or implemented here. No subscription, new service, library, TorBox/Usenet backend or deployment is selected by this research.

| Responsibility | Current implementation | Selected target |
| --- | --- | --- |
| Add-on source discovery | Shared administrator Stremio account and its installed add-ons | One shared AIOStreams configuration, queried by TED |
| Canonical catalog and source episode IDs | Direct Cinemeta | Retained |
| Descriptions, artwork, cast, people and selected series layout | TED TMDb/TVDB adapters and stored overrides | Retained |
| Local copies, RD mapping, exact-file selection, delivery and downloads | TED workflows and persistence | Retained |
| Personal external watched flags | Independent personal Stremio connections | Retained, independent of source aggregation |

AIOStreams' use of Stremio-compatible resource formats does not require keeping a Stremio account for discovery. Removing the account-based integration does not mean removing every third-party protocol name or rewriting persisted identifiers containing `stremio`.

## Stream lookup is separate from catalog search

Cinemeta continues to handle title search, discovery and canonical IDs. TED then requests sources for a known movie/episode. There are two potential AIOStreams integration routes: the ordinary Stremio `stream` resource already understood by TED's protocol adapter, or AIOStreams' optional `GET /api/v1/search` endpoint. Despite its name, that endpoint accepts media type/ID and returns streams; it does not search the catalog by title. Both routes return JSON and use AIOStreams' stream-processing pipeline [A1].

The optional endpoint provides normalized result fields and a separate per-source error envelope, which may simplify some adapter work. Its availability is **not a mandatory migration or hosting requirement**. The normal stream resource remains a valid candidate. Whichever route is chosen must preserve torrent/file identity, variant provenance, headers and TED's failure/cancellation rules. API fields can be null; enabling the endpoint does not establish that those contracts work.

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

Use a small named HTTP adapter rather than introducing a plug-in framework. First compare the normal Stremio stream resource with the optional AIOStreams-specific endpoint; reusing TED's current protocol is a valid approach. The optional API's current source exposes nullable hash/file index, URL, headers and generated binge-group information; the result's `addon` field is a display name, not the original manifest ID [A3]. Neither its field list nor an ordinary stream response proves every configured add-on supplies the required identity or existing preference keys can be reused.

Work remaining:

1. Configure one endpoint and validate real results for representative movies, episodes and multi-file packs. Establish exact source provenance, stable variant identity and the effect of host filters/formatting/deduplication.
2. Add endpoint/configuration storage and bounded authenticated requests; fence lookup, preparation and renewal across endpoint changes. Preserve partial failures, cancellation and secret redaction. Replace account-based discovery rather than keeping dual active discovery paths.
3. Preserve torrent-first identification and exact RD file behavior. Reject unsupported stream types and host status/error videos. Use direct HTTP only when the existing identity rules allow it; a successful link/HTTP status is not media validation.
4. Migrate source preferences only through verified correspondences. Keep unmatched historical entries and original selection provenance; do not collapse all add-ons to one AIOStreams label. Decide replacement source controls while preserving existing server-wide disablement semantics.
5. Update source UI/settings and necessary native DTOs, caches and bulk planning. Verify favorites, qualified-viewing Recent, automatic next-episode selection, offline reports and configuration replacement without history loss. Preserve stable payload/storage values unless a versioned contract change is necessary.
6. Remove obsolete discovery authentication and active UI/worker dependencies. Retain personal Stremio polling/outgoing flags, credentials in their proper scope, historical migrations and recovery data. Update runnable docs only when the actual runtime changes.

Planning allowance: approximately **7–12 focused engineering days**, including relevant behavior/race/native checks and representative integration acceptance, assuming a compatible configured endpoint. This is a scope estimate, not measured development time or a delivery commitment. Host-policy clarification, source-provenance gaps, provider-side identity loss or unsupported media routes can increase it. Keeping Cinemeta avoids a separate catalog/episode/history migration; no metadata-wide refactor is required for the selected work.

## Evidence required before rollout

An appropriate private endpoint should demonstrate:

- Authenticated stream lookup through the chosen supported protocol, with actual host settings, useful failures, effective rate allowances and source coverage; no assumption that defaults match upstream documentation or that the optional Search API is required.
- Stable movie/episode and release/file identity, distinct add-on variants, season-pack exact-file selection, and compatible favorites/Recent/binge behavior.
- Cancellation, retries, overlapping lookups and endpoint replacement without stale work publishing; retained mappings and personal history survive disconnection.
- Actual playback, forward/backward ranged seeks, link expiry/renewal, pause/resume and a substantial offline download. If the host transfers bytes, measure aggregate concurrent traffic and provider egress behavior with TED's other RD operations.
- Representative bulk episode planning and next-episode prefetch under realistic source/provider failures, without mutating owner history as test data.

These checks remain pending. Research inspected project documentation/code and public upstream/vendor material. No subscription configuration, authenticated hosted API, media transfer, latency benchmark or end-to-end client behavior was exercised. No runtime/code/data changes, GUI operation, purchase, deployment, commit or push occurred in this review. Existing unrelated working-tree work is preserved.

The owner observed that creating a Codex-mode chat instead of a ChatGPT Work chat restored multi-folder permissions. This review stays in TED's writable documentation scope; that observation is not a confirmed explanation of OpenAI platform behavior.

## Primary references

All links were checked December 8, 2026. Upstream main/dev documentation may be ahead of a deployed instance; vendor restrictions and prices can change.

- [A1 — AIOStreams stream-search API](https://aiostreams.org/apis/search/)
- [A2 — AIOStreams deployment and private hosting](https://aiostreams.org/getting-started/deployment/)
- [A3 — AIOStreams API result transformer](https://github.com/Viren070/AIOStreams/blob/main/packages/core/src/transformers/api.ts)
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
