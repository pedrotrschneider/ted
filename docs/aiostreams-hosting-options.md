# AIOStreams hosting options for TED

Reviewed December 8, 2026. Research only; no deployment or hosting subscription selected. The owner rejected AIOMetadata completely. Keep direct Cinemeta and TED's existing TMDb/TVDB enrichment. The [source migration review](source-aggregation-review.md) covers application changes and retained contracts.

## Recommendation

The owner chose public-instance testing before self-hosting, beginning with Yeb/ForTheWeak, and will now trial AIOStreams as their only Stremio add-on through the existing integration before deciding whether TED should use it exclusively. A possible later migration would support multiple independently configured primary/fallback instances; it is not selected for implementation now. Public testing and later external self-hosting preserve the home-outage goal. Oracle Always Free remains an alternative if public trials are unsuitable; a home-only instance cannot satisfy that independence criterion.

The future Teddy "Stremio mode" is context for this hosting choice, not an approved implementation in this task. Moving AIOStreams alone does not make current Teddy work without TED. No client fallback authentication, credential distribution, direct playback or event-reconciliation design is selected here.

Midnight, ForTheWeak and Kuu remain public candidates. None is verified here as an approved, compatible production backend for the whole TED server. The owner currently cannot access Viren/Midnight in their browser and created a Yeb configuration instead; that is not a verified global outage diagnosis. The earlier preference for Midnight was based on optional Search API client evidence; normal Stremio stream responses may suit TED equally well, so that evidence alone does not establish a better host.

Do not confuse Midnight's **ForTheWeebs** instances with Yeb's **ForTheWeak** instances. They are separate operators and configurations do not automatically transfer between them.

## External self-hosting: Oracle Always Free

Self-hosting means operating our own instance; it can run on rented/free cloud infrastructure rather than at home. AIOStreams' own deployment guide links to an Oracle setup guide [S3]. Its image publishing workflow targets both Linux amd64 and arm64 [O4]. These are upstream deployment/build facts, not a successful Oracle installation or tested selected image.

Oracle's current published A1 allowance is **1,500 OCPU-hours and 9,000 GB-hours per month**, equivalent to **2 OCPUs and 12 GB RAM**. It also lists **200 GB combined boot/block storage** and **10 TB monthly outbound transfer** [O1]. Use current account limits rather than the older 4-OCPU/24-GB figures repeated in some guides. For discovery-only aggregation, compute capacity looks reasonable; actual memory and latency are unmeasured. Relaying video through the VM is a different workload and is not selected.

Material caveats:

- **Capacity:** Always Free compute is tied to the tenancy's home region and can be unavailable when capacity is exhausted [O1]. Provisioning and recreating a VM are not guaranteed on demand.
- **Reclamation:** Oracle may reclaim idle Always Free instances. Its seven-day criteria include CPU and network utilization below 20%, plus memory below 20% for A1 [O1]. A lightly used lookup service could meet those conditions; merely serving occasional requests does not prove immunity. Keep independently recoverable configuration, secrets and persistent state.
- **Availability:** Free Tier has no SLA and Always Free-only use does not include Oracle technical support [O2]. External placement removes the shared home outage, not every service failure.
- **Source access:** upstream explicitly identifies some Oracle/datacenter ranges among Torrentio/strem.fun blocks [S3]. A successfully running container is not proof of useful source coverage. Validate the intended add-ons from the assigned IP before selecting Oracle. Any extra network service must retain independence from home; routing essential requests back through home would restore the original outage dependency.
- **Cost scope:** the 30-day trial is different from Always Free. On a paid account, usage beyond free allowances can be billed [O3]. Use explicitly eligible resources and current tenancy quotas; no account upgrade, billing change or cloud resource creation is authorized by this review.

For the independence goal, AIOStreams must keep its runtime configuration database and startup secrets off the home server too. A cloud container using TED's home PostgreSQL, home authentication or a required home proxy would still fail during a home outage. Use a self-contained external deployment with authenticated encrypted access; the specific networking/service implementation remains undecided.

Keep cloud discovery separate from media routing. Initially, TED can query an external aggregator while retaining its current RD resolution and delivery. Hosted AIOStreams features or underlying add-ons may themselves contact RD; do not assume source lookup always means zero provider operations. RD documents IP-denial errors and an indicative, non-exhaustive VPN allowance list [O5]. The assigned cloud IP and actual provider effects must be checked if those features are used. No claim is made that every Oracle IP is accepted or blocked by RD.

Oracle is held in reserve while the owner tests public instances first. If later evaluated, accept it as a best-effort low-cost deployment only after the chosen protocol, exact release identities and required sources work from that VM. If dependable unattended availability is the priority and capacity/reclamation becomes troublesome, compare a paid external VM or suitable managed instance. No cloud trial has been run.

## Self-hosting: what is required

Upstream supplies a single-container Compose definition with a persistent `/app/data` directory [S1]. Its sample environment uses SQLite, also supports PostgreSQL, and makes Redis optional for multiple replicas. It requires a base URL and a persistent encryption secret; losing/changing the secret prevents decrypting existing configurations [S2].

Proposed arrangement, not an installed configuration:

- One AIOStreams container on the chosen host, reachable independently of the home server if it is intended to support the outage scenario.
- Its own explicitly bind-mounted Config directory, including the configuration database and necessary state. Back it up consistently together with the encryption key and retained configuration; do not use container-layer or Docker-managed volume persistence.
- One administrator-owned source configuration. Under the current TED-mediated contract, Teddy keeps talking to TED and receives no provider configuration secrets; the future independent-client mode is not designed here.
- Authenticated encrypted connectivity from TED to the external host and a protected management route. A same-network-only HTTP address is sufficient only for a co-located deployment, which does not meet the new outage-independence goal. No certificate/proxy/VPN implementation is selected.
- Explicit authentication on the configuration page. Upstream otherwise permits people who find the address to create configurations; do not publish an unprotected instance [S3].

This proposal does not add Redis or an external identity provider to TED. SQLite would be AIOStreams' own supported storage, not a change to TED's PostgreSQL architecture. No storage implementation or container has been installed by this review.

Source lookup processes JSON and release information. With TED retaining media delivery, AIOStreams' work is not proportional to video bitrate and does not require a GPU/transcoding pipeline. Actual RAM/CPU/storage needs still depend on enabled sources, caches and concurrency. No defensible measured minimum for this exact workload was established, and this server's capacity was not benchmarked. A Docker deployment also avoids installing the upstream source-build toolchains on the host [S3].

## Self-hosting: restrictions that remain

| Area | What TED would control | Remaining constraint |
| --- | --- | --- |
| Stream lookup | Choose the normal Stremio resource or enable the optional Search API | The deployed response and its source identities still need validation |
| Add-on count and request throttles | Tune local instance settings | More parallel requests still cost CPU/connections and consume upstream quotas |
| Source availability | Select add-ons and their upstream instances | Their outages, host policies, credentials and IP restrictions remain |
| RD delivery | Keep resolution and byte delivery in TED | RD account/provider limits remain; all relevant fetches must use the intended egress |
| Bandwidth | No purchased media-proxy tier is required for lookup-only aggregation | The chosen host/network/provider limits still bound any traffic sent through them |
| Configuration/state | Own backups, credentials and update timing | Recovery, upgrades, disk space and service availability become our responsibility |
| Server users | No ElfHosted household policy on our own instance | Rules of the external services actually used still apply |

The current upstream settings document an enabled search API, a **15-add-on** default and **five stream API calls per IP per ten seconds**. Those are operator-controlled settings, not permanent product ceilings. Stream-type policies and regex access are configurable too [S4]. Adjust the local throttles for TED's shared egress and bounded bulk planning rather than describing self-hosting as automatically unlimited.

The optional Search API fetches streams for a known ID; Cinemeta still supplies title search. It is not required if the normal Stremio stream resource preserves TED's needed information. Each route can have its own throttles; the stream API defaults above are not a measured limit for every protocol or public host. Upstream also documents optional stream metadata in Stremio responses (`PROVIDE_STREAM_DATA`), but its availability and shape must be verified rather than inferred from the REST API [S4].

Self-hosting the aggregator does **not** self-host Torrentio, Comet, MediaFusion or every indexer behind it. Every remote component keeps its own restrictions. The Oracle/IP caveat above needs validation against the intended sources, rather than being treated as a blanket rejection of cloud hosting. No VPN/proxy workaround is selected.

In particular, choosing an ElfHosted public add-on behind our own AIOStreams does not remove that add-on's public-use restrictions. The [previously reviewed public terms](https://docs.elfhosted.com/legal/public-instances/) cover its public services generally. Choose underlying instances whose usage policy fits TED, rather than assuming self-hosting the outer aggregator makes every source suitable for automated/bulk planning.

The app includes optional media-serving engines and integrations [S5]. Their availability does not expand TED's approved scope: keep local P2P, archives, Usenet delivery, replacement media-server APIs and independent history ownership out of this integration. Allowing hash-bearing torrent results for discovery is distinct from starting torrent playback.

The initial design should leave automatic service wrapping, release failover, preloading/pre-caching that resolves media, and provider cleanup inactive unless their effects are demonstrated to preserve TED's contracts. Upstream describes wrapping as additional service resolution, and auto-removal can delete newly prepared provider entries [S6]. TED must retain exact-file selection, existing originals and release pins, and must not silently change release on failure. AIOStreams also has optional work continuing after caller timeout; cancellation tests need to account for the configured background behavior [S4].

AIOStreams can still request metadata internally to match sources. TMDb credentials are required for certain matching/release/bitrate options [S6]. That does not replace TED's direct Cinemeta catalog or authorize another metadata backend. Configure keys explicitly where needed and keep original TED source episode identity separate from any upstream lookup numbering.

The upstream project is AGPL-3.0 [S5]. Preserve its license/notices if packaging or modifying it. This review selects no fork or redistributed bundle.

## Other public instances

The official documentation treats public instances as independent deployments with their own databases, configuration custody and operator limits; Stable is preferred over Nightly for routine use [P1]. Public does not mean every API is enabled, unlimited, approved for server aggregation, or protected by an uptime promise.

Candidate addresses below were identified through project/client documentation, the Kuu operator's announcement and published instance lists. Where a channel is stated as reported, it is a directory/listing description, not a measured deployed image. The comparison [E3] is useful for discovering names; it is not sufficient evidence of another operator's current API quotas or permissions. Numeric caps and uptime percentages from that comparison are deliberately not adopted as verified limits.

| Candidate | Public address | Evidence and assessment for TED |
| --- | --- | --- |
| Midnight Stable | https://aiostreamsfortheweebsstable.midnightignite.me | Preferred Midnight channel to investigate for routine use. Its exact API settings and policies are unverified. |
| Midnight Nightly | https://aiostreamsfortheweebs.midnightignite.me | Strongest concrete external Search API example found: a Syncler integration targets this exact host [P2]. That proves the client's intended integration, not TED compatibility or operator approval. |
| Yeb / ForTheWeak Stable | https://aiostreams.fortheweak.cloud | Core Builds publishes compatibility work for this host's template/regex policies [P3]. A reasonable public trial candidate; that evidence does not verify its structured API or permit backend automation. Nightly is separately listed at https://aiostreams-nightly.fortheweak.cloud. |
| Kuu Stable | https://aiostreams.stremio.ru | Operator publishes stable/nightly hosting [P4]; current listing identifies this stable address [E3]. Plausible alternative, but exact source defaults, API quotas and shared-server permission remain unverified. |
| Viren, developer instance | https://aiostreams.viren070.me | Public lists report Nightly. Useful for upstream compatibility comparison, with moving-version risk; no production advantage for TED was established. |
| ATBP | https://aio.atbphosting.com | Public lists report Stable. Candidate only: no stronger API/policy/resource evidence for TED was found. |

The Midnight client deliberately requests direct HTTPS URLs and excludes unresolved torrents [P2]. TED needs a different acceptance test: verify hashes, file indexes, direct-HTTP rules and exact release renewal. Original upstream add-on provenance is not required; the owner approved resetting old stream Favorites/Recent and designing their AIOS identifier later. A client successfully consuming URLs is not proof that the host supplies TED's required torrent identity.

Core Builds' documentation is primary evidence for its own template compatibility tests, not a host contract. In particular, its broad claims about unlimited paid hosting and unrestricted self-hosting should not override the instance settings documented upstream or the more specific ElfHosted operational limits in the source review.

## Public-host selection criteria

Before using one as TED's only aggregator, establish:

1. Stream lookup works with an administrator-owned configuration through a supported protocol. Test the normal Stremio stream resource; the separate structured Search API is optional. An anonymous 401/403 or a working configure page alone is insufficient.
2. The operator permits one shared server configuration, background next-episode lookup and bounded bulk download planning. Lack of a published prohibition is not documented support; do not assume ElfHosted's particular rules apply to every community host either.
3. Required upstream sources and raw identity-bearing results survive host stream-type policies, filters, deduplication and any proxy wrapping.
4. Effective per-IP/configuration limits, retry behavior and cache handling fit TED's aggregate workload. Avoid sending a device address to evade the server's limit.
5. Provider egress and secret custody are acceptable. Prefer returning source identities while TED uses its existing RD adapter; do not mix hosted RD media operations with local RD operations without verifying account behavior.
6. Endpoint replacement preserves retained mappings and selected release/file identity. All old shared stream Favorites/Recent will reset at the AIOS-only migration, with a new identifier to be designed later; original add-on keys need no correspondence. Export/import does not guarantee the same UUID, install URL or secrets across hosts.

Stable public hosting can be a practical initial trial. External self-hosting gives the owner control of tuning, source policy, credentials and update timing while preserving independence from the home outage. The reliability of the chosen cloud tier is a separate question. The application adapter should accept a configured compatible endpoint so changing hosting later does not require another source-system rewrite.

## Yeb direct testing

The owner-formatter retest at `06:33–06:34 UTC` returned Matrix/S1E1/S1E2 **13/15/15** ordinary results (HTTP 200, **3.805/1.999/2.749 s**), with **13/14/14** hash footers; all names had lightning prefixes and all results had binge groups. The owner subsequently authorized narrow versioned-footer parsing/stripping and a native Favorite cache scope fix under existing Stremio discovery. Fresh `07:21 UTC` requests returned the supported footer on all **13/15** movie/episode results; the isolated production parser accepted all 28 and stripped every footer. Lightning/cached hints do not prove In RD Account. No full migration or preference reset is implemented. See [the retest](source-aggregation-review.md#owner-formatter-retest-and-current-stremio-trial); current evidence is `.devbox/aiostreams-handoff-20261208-1KmyJC/implementation-coxorQ/`, with earlier records retained separately.

Original pre-formatter measurements follow; the earlier comparison favoring API hash coverage is historical, not a requirement to use that endpoint:

On December 8, 2026, `05:11–05:12 UTC`, direct Mac/Devbox requests succeeded against the owner's existing configuration. The manifest advertised **2.38.1** (HTTP 200, 0.957 s). Normal stream lookups returned 16 Matrix and 14 Breaking Bad S1E1 results (HTTP 200, 2.101/1.783 s). Basic-auth Search API calls for the same `type`/`id` returned matching result/URL multisets with `success: true` in 1.399/1.028 s. Both API responses also reported **Knaben API error (403): Forbidden** as a partial-source failure. An independent example.com control returned 200 in 0.053 s. These are five bounded sequential Yeb requests, not a rate/availability benchmark.

Search API was the better observed identity representation: valid torrent hashes in 16/16 movie and 13/14 episode results versus none in ordinary output. Valid nonnegative indexes existed in 3 movie/7 episode results; two other ComeTorz episode indexes were **-1** and may be filtered with diagnostics, retaining 16 movie/12 episode candidates. The Meteor episode lacking both torrent/video hashes remains a supported direct-URL candidate without RD Direct Play. Neither finding is a host-selection blocker. Generated groups could combine different releases, so they cannot pin exact bytes. Original add-on provenance was absent but is not required under the owner's preference-reset decision. Normal responses supplied no optional `streamData`, which is not required for direct-URL support. See [the source review](source-aggregation-review.md#yeb-direct-tests-and-desired-failover) for complete evidence and remaining acceptance checks. Actual playback was not tested, and the optional API is not a general requirement.

[The handoff](aiostreams-handoff.md) retains the protected local manifest location. UUID was read from that file, the owner entered the original password securely outside chat, and the temporary password file was removed after testing. Redacted request/comparison reports are `.devbox/aiostreams-handoff-20261208-1KmyJC/direct-jHwNtZ/`; raw provider-URL responses remain private and ignored. The canceled utility stays removed. The earlier `05:02:31Z` DNS failure and denied SSH were restrictions of the previous executor, not evidence of a Yeb outage.

## Verification and limits

This review read upstream deployment/configuration source, public client/template implementations and operator material; the continuation also inspected published v2.38.1 transformers matching Yeb's advertised version. The deployed image/patches were not independently verified. Earlier web status requests and a Midnight DNS check were inaccessible in the restricted executor. Current successful Yeb requests supersede that environment's network limitation for this host, without establishing other hosts' status.

Oracle evaluation remains documentation-based; no account, capacity reservation, VM, deployment or assigned IP was inspected. Yeb's ordinary/API lookups work, and the later narrow trial implementation supports the versioned footer and native cache scope without selecting an AIOS-only migration. Operator permission for shared/background/bulk workload, quotas and actual media behavior remain pending. The owner authorized code commits/pushes and CI monitoring; no host configuration/operator contact, subscription, service deployment, GUI operation or preference reset occurred. No playback URL, direct RD call or history route was requested; configured lookup resolution/pre-cache effects were not audited. A self-hosted container has not been started or benchmarked. See IMPLEMENTATION for local code-check evidence and limits.

## Primary references and discovery material

- [S1 — Upstream Compose definition](https://github.com/Viren070/AIOStreams/blob/main/compose.yaml)
- [S2 — Bootstrap/storage sample](https://github.com/Viren070/AIOStreams/blob/main/.env.sample)
- [S3 — Deployment, authentication, private URLs and upstream IP blocks](https://aiostreams.org/getting-started/deployment/)
- [S4 — Operator settings, API limits and background requests](https://aiostreams.org/configuration/environment-variables/)
- [S5 — Upstream feature scope and license](https://github.com/Viren070/AIOStreams)
- [S6 — Matching, fetching, wrapping and cleanup behavior](https://aiostreams.org/configuration/options/)
- [P1 — Upstream public instance guidance](https://github.com/Viren070/AIOStreams/blob/main/packages/docs/content/docs/getting-started/public-instances.mdx)
- [P2 — Client implementation targeting Midnight Nightly Search API](https://github.com/Cxsmo-ai/syncler-aiostreams)
- [P3 — Core Builds' own host/template compatibility guidance](https://github.com/brevityA/Core-Builds/blob/main/docs/importing.mdx)
- [P4 — Kuu operator's public hosting announcement](https://www.reddit.com/r/StremioAddons/comments/1omih0n/introducing_the_kuulection/)
- [E3 — ElfHosted's public-instance comparison; candidate discovery only](https://docs.elfhosted.com/stremio-addons/guide/aiostreams-instances/)
- [O1 — Oracle Always Free resource allowances, capacity and idle reclamation](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm)
- [O2 — Oracle Free Tier support and availability FAQ](https://www.oracle.com/cloud/free/faq/)
- [O3 — Oracle free/trial/paid account distinction](https://www.oracle.com/cloud/free/)
- [O4 — Upstream amd64/arm64 image publishing configuration](https://github.com/Viren070/AIOStreams/blob/main/.github/workflows/deploy-docker.yml)
- [O5 — RD IP behavior: API errors](https://app.real-debrid.com/) and [indicative VPN allowances](https://real-debrid.com/vpn)
