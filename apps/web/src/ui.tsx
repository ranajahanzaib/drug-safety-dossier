import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Activity,
  AlertCircle,
  ArrowDownRight,
  ArrowUpRight,
  Bell,
  BookOpen,
  ChevronDown,
  ChevronRight,
  CircleHelp,
  Clock3,
  Command,
  Database,
  Download,
  FileCheck2,
  FileClock,
  Filter,
  FlaskConical,
  LayoutDashboard,
  Menu,
  Search,
  Shield,
  ShieldAlert,
  SlidersHorizontal,
  Tag,
  X,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";

type Drug = { name: string; category: string };
type Evidence = {
  source: string;
  url: string;
  retrievedAt?: string;
  sourceUpdatedAt?: string;
  count?: number;
  data?: any;
  error?: string;
  status?: string;
  snapshotId?: string;
  contentHash?: string;
  stale?: boolean;
  storageError?: string;
};
type Dossier = {
  drug: Drug;
  generatedAt: string;
  sources: Record<string, Evidence>;
};
type SnapshotStatus = {
  source: string;
  url: string;
  retrievedAt: string;
  sourceUpdatedAt?: string;
  snapshotId: string;
  contentHash: string;
  httpStatus: number;
  recordCount: number;
  matchingRecords?: number;
  status: string;
};
const money = (v?: number) =>
  v == null ? "—" : new Intl.NumberFormat("en-US").format(v);
const api = async <T,>(url: string): Promise<T> => {
  const r = await fetch(url);
  if (!r.ok) throw Error(`Request failed (${r.status})`);
  return r.json();
};
export default function App() {
  const routePage = (path: string) =>
    path === "/watchlists"
      ? "Watchlists"
      : path === "/inbox"
        ? "Regulatory inbox"
        : path === "/data-sources"
          ? "Data quality"
          : path === "/labels/changes" || path.startsWith("/labels/compare/")
            ? "Label changes"
            : path.startsWith("/drugs/")
              ? "Drug dossiers"
              : "Overview";
  const routeDrug = () =>
    window.location.pathname.match(/^\/drugs\/([^/]+)/)?.[1] || "lisinopril";
  const routeLabel = () =>
    window.location.pathname.match(
      /^\/labels\/compare\/([0-9a-f-]{36})(?:\/|$)/i,
    )?.[1] || "";
  const routeVersions = () =>
    window.location.pathname.match(
      /^\/labels\/compare\/[0-9a-f-]{36}\/(\d+)\/(\d+)/i,
    );
  const [query, setQuery] = useState(""),
    [selected, setSelected] = useState(routeDrug()),
    [page, setPage] = useState(routePage(window.location.pathname)),
    [period, setPeriod] = useState("5 years"),
    [navOpen, setNavOpen] = useState(false),
    [saved, setSaved] = useState<string[]>(() => {
      try {
        const value = JSON.parse(
          localStorage.getItem("pharmalens.watchlist") || "[]",
        );
        return Array.isArray(value) ? value : [];
      } catch {
        return [];
      }
    }),
    [reactionFilter, setReactionFilter] = useState(false),
    [reactionTerm, setReactionTerm] = useState(""),
    [labelSetId, setLabelSetId] = useState(routeLabel()),
    [fromVersion, setFromVersion] = useState(routeVersions()?.[1] || ""),
    [toVersion, setToVersion] = useState(routeVersions()?.[2] || "");
  const queryClient = useQueryClient();
  useEffect(() => {
    const onPop = () => {
      setPage(routePage(window.location.pathname));
      setSelected(routeDrug());
      setLabelSetId(routeLabel());
      setFromVersion(routeVersions()?.[1] || "");
      setToVersion(routeVersions()?.[2] || "");
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);
  useEffect(() => {
    localStorage.setItem("pharmalens.watchlist", JSON.stringify(saved));
  }, [saved]);
  const navigate = (next: string) => {
    const paths: Record<string, string> = {
      Overview: "/",
      "Drug dossiers": `/drugs/${selected}`,
      "Label changes": "/labels/changes",
      "Regulatory inbox": "/inbox",
      Watchlists: "/watchlists",
      "Data quality": "/data-sources",
    };
    setPage(next);
    window.history.pushState({}, "", paths[next] || "/");
    setNavOpen(false);
  };
  const selectLabelFamily = (setid: string) => {
    setLabelSetId(setid);
    setFromVersion("");
    setToVersion("");
    setPage("Label changes");
    window.history.pushState({}, "", `/labels/compare/${setid}`);
  };
  const syncCompareURL = (from: string, to: string) => {
    setFromVersion(from);
    setToVersion(to);
    if (labelSetId && from && to)
      window.history.pushState(
        {},
        "",
        `/labels/compare/${labelSetId}/${from}/${to}`,
      );
  };
  const drugs = useQuery({
    queryKey: ["drugs", query],
    queryFn: () => api<Drug[]>(`/api/drugs?q=${encodeURIComponent(query)}`),
  });
  const dossier = useQuery({
    queryKey: ["dossier", selected, period],
    queryFn: () =>
      api<Dossier>(
        `/api/dossier/${encodeURIComponent(selected)}?period=${encodeURIComponent(period)}`,
      ),
    enabled: !!selected,
    staleTime: 300000,
    retry: 1,
  });
  const snapshotStatus = useQuery({
    queryKey: ["source-status"],
    queryFn: () =>
      api<{ cacheTtl: string; sources: SnapshotStatus[] }>(
        "/api/sources/status",
      ),
    staleTime: 30000,
  });
  const labelHistory = useQuery({
    queryKey: ["label-history", labelSetId],
    queryFn: () =>
      api<{
        setId: string;
        title: string;
        history: { spl_version: number; published_date: string }[];
        source: Evidence;
      }>(`/api/labels/${encodeURIComponent(labelSetId)}/history`),
    enabled: !!labelSetId,
    staleTime: 300000,
    retry: 1,
  });
  const versions = labelHistory.data?.history || [];
  const compareFrom = Number(fromVersion || versions[1]?.spl_version || 0);
  const compareTo = Number(toVersion || versions[0]?.spl_version || 0);
  const labelComparison = useQuery({
    queryKey: ["label-comparison", labelSetId, compareFrom, compareTo],
    queryFn: () =>
      api<any>(
        `/api/labels/${encodeURIComponent(labelSetId)}/compare?from=${compareFrom}&to=${compareTo}`,
      ),
    enabled: !!labelSetId && compareFrom > 0 && compareTo > compareFrom,
    staleTime: 300000,
    retry: 1,
  });
  useEffect(() => {
    if (dossier.data?.generatedAt)
      queryClient.invalidateQueries({ queryKey: ["source-status"] });
  }, [dossier.data?.generatedAt, queryClient]);
  const current = drugs.data?.find(
    (d) => d.name.toLowerCase().replaceAll(" ", "-") === selected,
  ) || {
    name: selected
      .replaceAll("-", " ")
      .replace(/\b\w/g, (m) => m.toUpperCase()),
    category: "Catalog",
  };
  const reactions = dossier.data?.sources?.faers?.data || [];
  const labels = dossier.data?.sources?.labels?.data || [];
  const recalls = dossier.data?.sources?.recalls?.data || [];
  const shortages = dossier.data?.sources?.shortages?.data || [];
  const approvals = dossier.data?.sources?.approvals?.data || [];
  const sourceList = Object.values(dossier.data?.sources || {});
  const sourceCount = sourceList.filter(
    (s) =>
      s.status === "available" ||
      s.status === "no_matching_records" ||
      s.status === "stale",
  ).length;
  const sourceTotal = sourceList.length;
  const hasStaleSources = sourceList.some(
    (s) => s.stale || s.status === "stale",
  );
  const liveStatus =
    dossier.isError || (sourceTotal > 0 && sourceCount === 0)
      ? { label: "SOURCES OFFLINE", tone: "offline" }
      : hasStaleSources
        ? { label: "CACHED SNAPSHOTS", tone: "stale" }
        : { label: "LIVE SOURCES", tone: "live" };
  const totalEvents = dossier.data?.sources?.faers?.count;
  const displayedReactions = reactions
    .filter((r: any) =>
      String(r.term || "")
        .toLowerCase()
        .includes(reactionTerm.trim().toLowerCase()),
    )
    .slice(0, 8);
  const nav = [
    ["Overview", LayoutDashboard],
    ["Drug dossiers", FlaskConical],
    ["Label changes", FileClock],
    ["Regulatory inbox", Bell],
    ["Watchlists", Shield],
    ["Data quality", Database],
  ] as const;
  const filtered = useMemo(() => drugs.data || [], [drugs.data]);
  const searchSelect = (d: Drug) => {
    const slug = d.name.toLowerCase().replaceAll(" ", "-");
    setSelected(slug);
    setQuery("");
    setPage("Drug dossiers");
    window.history.pushState({}, "", `/drugs/${slug}`);
  };
  const exportDossier = () => {
    if (!dossier.data) return;
    const blob = new Blob([JSON.stringify(dossier.data, null, 2)], {
      type: "application/json",
    });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `pharmalens-${selected}-evidence.json`;
    a.click();
    URL.revokeObjectURL(a.href);
  };
  return (
    <div className="shell">
      <aside className={`sidebar ${navOpen ? "open" : ""}`}>
        <div className="brand">
          <div className="brandmark">
            <Shield size={19} />
          </div>
          <span>
            Pharma<span className="brand-light">Lens</span>
          </span>
          <button
            className="icon mobile-close"
            onClick={() => setNavOpen(false)}
            aria-label="Close navigation"
          >
            <X size={18} />
          </button>
        </div>
        <div className="workspace">
          <div className="workspace-logo">
            <Shield size={17} />
          </div>
          <div>
            <b>PharmaLens</b>
            <small>Local evidence view</small>
          </div>
          <ChevronDown size={15} />
        </div>
        <div className="nav-label">WORKSPACE</div>
        <nav>
          {nav.map(([n, I]) => (
            <button
              key={n}
              onClick={() => navigate(n)}
              className={`nav-item ${page === n ? "active" : ""}`}
            >
              <I size={17} />
              <span>{n}</span>
            </button>
          ))}
        </nav>
        <div className="nav-label tools-label">SAVED VIEWS</div>
        <button className="nav-item" onClick={() => navigate("Watchlists")}>
          <Tag size={17} />
          <span>Priority ingredients</span>
          <span className="dot teal" />
        </button>
        <button className="nav-item" onClick={() => navigate("Label changes")}>
          <Clock3 size={17} />
          <span>Recent label records</span>
        </button>
        <div className="side-bottom">
          <div className="sync-card">
            <div className="sync-title">
              <span className="status-dot" />
              {snapshotStatus.data?.sources.length
                ? `${snapshotStatus.data.sources.length} source snapshots`
                : "Source snapshots"}
            </div>
            <p>
              {snapshotStatus.data?.sources[0]?.retrievedAt
                ? `Latest retrieval ${new Date(snapshotStatus.data.sources[0].retrievedAt).toLocaleString()}`
                : "Retrieved when a dossier is opened"}
            </p>
            <button onClick={() => dossier.refetch()}>
              <Activity size={13} /> Refresh sources
            </button>
          </div>
          <div className="user-row">
            <div className="avatar">
              <Activity size={14} />
            </div>
            <div>
              <b>Local session</b>
              <small>Browser only</small>
            </div>
            <ChevronDown size={14} />
          </div>
        </div>
      </aside>
      <main className="main">
        <header className="topbar">
          <button
            className="icon menu-btn"
            onClick={() => setNavOpen(true)}
            aria-label="Open navigation"
          >
            <Menu />
          </button>
          <div className="breadcrumbs">
            <a
              href="/"
              onClick={(e) => {
                e.preventDefault();
                navigate("Overview");
              }}
            >
              Workspace
            </a>
            <ChevronRight size={14} />
            <span>{page}</span>
          </div>
          <div className="top-actions">
            <div className={`live-pill ${liveStatus.tone}`}>
              <i />
              {liveStatus.label}
            </div>
            <button
              className="icon notification"
              aria-label="Regulatory inbox"
              onClick={() => navigate("Regulatory inbox")}
            >
              <Bell size={18} />
            </button>
            <button
              className="help-btn"
              onClick={() => navigate("Data quality")}
            >
              <CircleHelp size={17} /> Help
            </button>
          </div>
        </header>
        <div
          className={`content ${page === "Data quality" ? "data-quality-page" : ""} ${page === "Watchlists" ? "watchlists-page" : ""} ${page === "Label changes" ? "label-changes-page" : ""} ${page === "Regulatory inbox" ? "inbox-page" : ""}`}
        >
          <div className="page-head">
            <div>
              <div className="eyebrow">
                <span className="eyebrow-mark">
                  <Activity size={12} />
                </span>{" "}
                REGULATORY INTELLIGENCE <span className="slash">/</span>{" "}
                {page.toUpperCase()}
              </div>
              <h1>{page === "Overview" ? "Good morning, Rana" : page}</h1>
              <p className="intro">
                A source-backed view of drug safety signals and regulatory
                activity.
              </p>
            </div>
            <div className="head-actions">
              <button
                className="button secondary"
                onClick={() =>
                  setSaved((x) =>
                    x.includes(selected)
                      ? x.filter((a) => a !== selected)
                      : [...x, selected],
                  )
                }
              >
                <Tag size={16} />
                {saved.includes(selected) ? "Watching" : "Add to watchlist"}
              </button>
              <button className="button primary" onClick={exportDossier}>
                <Download size={16} /> Export dossier
              </button>
            </div>
          </div>
          <section className="search-panel">
            <div className="search-icon">
              <Search size={19} />
            </div>
            <div className="search-main">
              <label htmlFor="drug-search">
                Search drug ingredients, brands, or identifiers
              </label>
              <div className="search-input">
                <input
                  id="drug-search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && filtered[0])
                      searchSelect(filtered[0]);
                  }}
                  placeholder="Try lisinopril, Ozempic, or an NDC…"
                />
                <span className="shortcut">
                  <Command size={12} /> K
                </span>
              </div>
            </div>
            <button
              className="search-browse"
              onClick={() => setQuery(query ? "" : " ")}
            >
              <span>Browse catalog</span>
              <ChevronDown size={16} />
            </button>
            {query && (
              <div className="suggestions">
                {filtered.slice(0, 8).map((d) => (
                  <button key={d.name} onClick={() => searchSelect(d)}>
                    <span className="suggestion-icon">
                      <FlaskConical size={15} />
                    </span>
                    <span>
                      <b>{d.name}</b>
                      <small>{d.category}</small>
                    </span>
                    <ChevronRight size={15} />
                  </button>
                ))}
                {drugs.isLoading && (
                  <div className="suggestion-empty">Searching catalog…</div>
                )}
                {!drugs.isLoading && !filtered.length && (
                  <div className="suggestion-empty">
                    No matching catalog entry
                  </div>
                )}
              </div>
            )}
          </section>
          {page === "Data quality" && (
            <section className="panel quality-page-panel">
              <div className="panel-head">
                <div>
                  <h3>Source coverage and freshness</h3>
                  <p>
                    Cache TTL {snapshotStatus.data?.cacheTtl || "—"} · stored
                    responses are content addressed
                  </p>
                </div>
                <button
                  className="text-button"
                  onClick={() => {
                    snapshotStatus.refetch();
                    dossier.refetch();
                  }}
                >
                  Refresh status <Activity size={13} />
                </button>
              </div>
              {snapshotStatus.data?.sources.map((s, i) => (
                <div className="quality-row" key={`${s.snapshotId}-${i}`}>
                  <span className={`quality-state ${s.status}`} />
                  <div className="quality-main">
                    <b>{s.source}</b>
                    <small>
                      {s.status === "no_matching_records"
                        ? "No matching records for the stored query"
                        : s.status === "available"
                          ? "Last observed source response"
                          : s.status}
                    </small>
                  </div>
                  <div className="quality-meta">
                    <span>{new Date(s.retrievedAt).toLocaleString()}</span>
                    <code>{s.contentHash.slice(0, 12)}</code>
                  </div>
                  <a href={s.url} target="_blank" rel="noreferrer">
                    Source query <ArrowUpRight size={12} />
                  </a>
                </div>
              ))}
              {snapshotStatus.isLoading && (
                <EmptyData loading text="Loading source snapshot status." />
              )}
              {!snapshotStatus.isLoading &&
                !snapshotStatus.data?.sources.length && (
                  <EmptyData
                    loading={false}
                    text="Open a dossier to create the first verified source snapshots."
                  />
                )}
              <p className="quality-footnote">
                Snapshot payloads are retained locally. A missing snapshot or
                source failure is not evidence that no regulatory record exists.
              </p>
            </section>
          )}
          {page === "Watchlists" && (
            <section className="panel watchlist-page-panel">
              <div className="panel-head">
                <div>
                  <h3>Watched ingredients</h3>
                  <p>
                    Stored in this browser profile; not synchronized to an
                    account.
                  </p>
                </div>
                <span className="tiny-badge">{saved.length} SAVED</span>
              </div>
              {saved.map((slug) => (
                <div className="record-row watchlist-record" key={slug}>
                  <span className="record-marker teal" />
                  <div>
                    <b>
                      {slug
                        .replaceAll("-", " ")
                        .replace(/\b\w/g, (m) => m.toUpperCase())}
                    </b>
                    <small>Generic ingredient dossier</small>
                  </div>
                  <button
                    className="text-button"
                    onClick={() => {
                      const item = drugs.data?.find(
                        (d) =>
                          d.name.toLowerCase().replaceAll(" ", "-") === slug,
                      );
                      if (item) searchSelect(item);
                    }}
                  >
                    Open <ChevronRight size={13} />
                  </button>
                  <button
                    className="text-button remove-watch"
                    onClick={() =>
                      setSaved((items) => items.filter((x) => x !== slug))
                    }
                  >
                    Remove
                  </button>
                </div>
              ))}
              {!saved.length && (
                <EmptyData
                  loading={false}
                  text="Add an ingredient from its dossier to keep it on this watchlist."
                />
              )}
            </section>
          )}
          {page === "Label changes" && (
            <>
              <section className="panel label-page-panel">
                <div className="panel-head">
                  <div>
                    <h3>Observed submitted label records</h3>
                    <p>
                      Effective dates from openFDA records for {current.name}.
                      Select a DailyMed label family to inspect its published
                      versions.
                    </p>
                  </div>
                  <span className="tiny-badge">{labels.length} LOADED</span>
                </div>
                {labels.map((l: any, i: number) => (
                  <div className="activity-item label-page-row" key={l.id || i}>
                    <span className="activity-icon blue">
                      <FileCheck2 size={16} />
                    </span>
                    <div>
                      <b>
                        {l.openfda?.brand_name?.[0] ||
                          l.openfda?.generic_name?.[0] ||
                          current.name}
                      </b>
                      <p>
                        Effective {l.effective_time || "date unavailable"} ·{" "}
                        {l.openfda?.manufacturer_name?.[0] ||
                          "Labeler not returned"}
                      </p>
                      <a
                        href={
                          l.openfda?.spl_set_id?.[0]
                            ? `https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=${l.openfda.spl_set_id[0]}`
                            : dossier.data?.sources.labels.url
                        }
                        target="_blank"
                        rel="noreferrer"
                      >
                        Open source label <ArrowUpRight size={12} />
                      </a>
                    </div>
                    {l.openfda?.spl_set_id?.[0] && (
                      <button
                        className="text-button compare-link"
                        onClick={() =>
                          selectLabelFamily(l.openfda.spl_set_id[0])
                        }
                      >
                        Compare versions <ChevronRight size={13} />
                      </button>
                    )}
                  </div>
                ))}
                {dossier.isLoading && (
                  <EmptyData
                    loading
                    text="Retrieving submitted label records."
                  />
                )}
                {!dossier.isLoading && !labels.length && (
                  <EmptyData
                    loading={false}
                    error={dossier.data?.sources.labels?.error}
                    text="No submitted label record was returned for this query."
                  />
                )}
              </section>
              <section className="panel compare-workspace">
                <div className="panel-head">
                  <div>
                    <h3>Label version comparison</h3>
                    <p>
                      {labelHistory.data?.title ||
                        "Choose a product-specific SPL family above to load DailyMed history."}
                    </p>
                  </div>
                  {labelSetId && (
                    <span className="tiny-badge">SAME SPL FAMILY</span>
                  )}
                </div>
                {!labelSetId && (
                  <EmptyData
                    loading={false}
                    text="Choose Compare versions on a label record to select an SPL family."
                  />
                )}
                {labelSetId && labelHistory.isLoading && (
                  <EmptyData
                    loading
                    text="Retrieving DailyMed version history."
                  />
                )}
                {labelSetId && labelHistory.isError && (
                  <EmptyData
                    loading={false}
                    error="DailyMed version history could not be retrieved."
                    text="Verify the selected SPL set ID at DailyMed."
                  />
                )}
                {labelSetId && labelHistory.data && versions.length < 2 && (
                  <EmptyData
                    loading={false}
                    text="DailyMed returned fewer than two versions for this SPL family; no comparison can be generated."
                  />
                )}
                {labelSetId && versions.length >= 2 && (
                  <>
                    <div className="compare-controls">
                      <label>
                        Earlier version
                        <select
                          aria-label="Earlier label version"
                          value={String(compareFrom)}
                          onChange={(e) =>
                            syncCompareURL(e.target.value, String(compareTo))
                          }
                        >
                          {versions
                            .filter((v) => v.spl_version < compareTo)
                            .map((v) => (
                              <option key={v.spl_version} value={v.spl_version}>
                                Version {v.spl_version} · {v.published_date}
                              </option>
                            ))}
                        </select>
                      </label>
                      <ArrowDownRight size={16} />
                      <label>
                        Later version
                        <select
                          aria-label="Later label version"
                          value={String(compareTo)}
                          onChange={(e) =>
                            syncCompareURL(String(compareFrom), e.target.value)
                          }
                        >
                          {versions
                            .filter((v) => v.spl_version > compareFrom)
                            .map((v) => (
                              <option key={v.spl_version} value={v.spl_version}>
                                Version {v.spl_version} · {v.published_date}
                              </option>
                            ))}
                        </select>
                      </label>
                    </div>
                    {labelComparison.isLoading && (
                      <EmptyData
                        loading
                        text="Retrieving and comparing the selected original SPL documents."
                      />
                    )}
                    {labelComparison.isError && (
                      <EmptyData
                        loading={false}
                        error="The selected historical documents could not be compared."
                        text="DailyMed may not have the requested archive version."
                      />
                    )}
                    {labelComparison.data && (
                      <>
                        <div className="compare-summary">
                          <b>
                            {labelComparison.data.comparison.changedCount}{" "}
                            changed sections
                          </b>
                          <span>
                            Whitespace normalized · same SPL set ID ·
                            deterministic comparison
                          </span>
                          <button
                            className="text-button"
                            onClick={() => {
                              const blob = new Blob(
                                [JSON.stringify(labelComparison.data, null, 2)],
                                { type: "application/json" },
                              );
                              const link = document.createElement("a");
                              link.href = URL.createObjectURL(blob);
                              link.download = `pharmalens-label-diff-${labelSetId}-${compareFrom}-${compareTo}.json`;
                              link.click();
                              URL.revokeObjectURL(link.href);
                            }}
                          >
                            <Download size={14} /> Export diff
                          </button>
                        </div>
                        {labelComparison.data.comparison.changedCount === 0 && (
                          <p className="compare-no-changes">
                            No section text changes were detected between these
                            versions. Source documents and version metadata
                            remain available below.
                          </p>
                        )}
                        <div className="compare-evidence">
                          <a
                            href={`/api/snapshots/${labelComparison.data.from.document.snapshotId}`}
                          >
                            Earlier original snapshot <ArrowUpRight size={12} />
                          </a>
                          <a
                            href={`/api/snapshots/${labelComparison.data.to.document.snapshotId}`}
                          >
                            Later original snapshot <ArrowUpRight size={12} />
                          </a>
                        </div>
                        {labelComparison.data.comparison.changes.map(
                          (change: any) => (
                            <details className="diff-section" key={change.code}>
                              <summary>
                                <span
                                  className={`priority-tag ${change.priority}`}
                                >
                                  {change.priority}
                                </span>
                                <b>
                                  {change.titleAfter ||
                                    change.titleBefore ||
                                    change.name}
                                </b>
                                <small>
                                  {change.kind} · section {change.code}
                                </small>
                              </summary>
                              <div className="diff-body">
                                {change.removedWords?.length > 0 && (
                                  <p>
                                    <b>Removed text:</b>{" "}
                                    {change.removedWords.join(" ")}
                                    {change.wordDiffTruncated
                                      ? " (word diff truncated)"
                                      : ""}
                                  </p>
                                )}
                                {change.addedWords?.length > 0 && (
                                  <p>
                                    <b>Added text:</b>{" "}
                                    {change.addedWords.join(" ")}
                                  </p>
                                )}
                                {change.before && (
                                  <div>
                                    <b>Earlier source text</b>
                                    <p>{change.before}</p>
                                  </div>
                                )}
                                {change.after && (
                                  <div>
                                    <b>Later source text</b>
                                    <p>{change.after}</p>
                                  </div>
                                )}
                              </div>
                            </details>
                          ),
                        )}
                      </>
                    )}
                  </>
                )}
              </section>
            </>
          )}
          {page === "Regulatory inbox" && (
            <section className="panel inbox-page-panel">
              <div className="panel-head">
                <div>
                  <h3>Regulatory source records</h3>
                  <p>
                    Evidence records surfaced by the active ingredient query; no
                    automated safety alerts are generated from FAERS counts.
                  </p>
                </div>
                <span className="tiny-badge">HUMAN REVIEW</span>
              </div>
              {[
                ...recalls
                  .slice(0, 4)
                  .map((r: any) => ({
                    type: "Recall record",
                    title:
                      r.product_description ||
                      r.recall_number ||
                      "FDA enforcement record",
                    detail: `${r.classification || "Classification not specified"} · ${r.recall_initiation_date || "Date unavailable"}`,
                    url: dossier.data?.sources.recalls.url,
                  })),
                ...shortages
                  .slice(0, 4)
                  .map((s: any) => ({
                    type: "Shortage record",
                    title: s.generic_name || s.proprietary_name || current.name,
                    detail: `${s.status || "Source status not specified"} · ${s.update_date || "Date unavailable"}`,
                    url: dossier.data?.sources.shortages.url,
                  })),
                ...labels
                  .slice(0, 4)
                  .map((l: any) => ({
                    type: "Submitted label record",
                    title:
                      l.openfda?.brand_name?.[0] ||
                      l.openfda?.generic_name?.[0] ||
                      current.name,
                    detail: `Effective ${l.effective_time || "date unavailable"} · ${l.openfda?.manufacturer_name?.[0] || "Labeler not returned"}`,
                    url: l.openfda?.spl_set_id?.[0]
                      ? `https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=${l.openfda.spl_set_id[0]}`
                      : dossier.data?.sources.labels.url,
                  })),
              ].map((event, i) => (
                <div
                  className="record-row inbox-record"
                  key={`${event.type}-${i}`}
                >
                  <span className="record-marker amber" />
                  <div>
                    <b>
                      {event.type} · {event.title}
                    </b>
                    <small>{event.detail}</small>
                  </div>
                  {event.url && (
                    <a href={event.url} target="_blank" rel="noreferrer">
                      Evidence <ArrowUpRight size={12} />
                    </a>
                  )}
                </div>
              ))}
              {dossier.isLoading && (
                <EmptyData loading text="Retrieving regulatory records." />
              )}
              {!dossier.isLoading &&
                !recalls.length &&
                !shortages.length &&
                !labels.length && (
                  <EmptyData
                    loading={false}
                    text="No matching source records are available for this query."
                  />
                )}
            </section>
          )}
          <div className="section-title">
            <div>
              <h2>Safety overview</h2>
              <span className="selected-drug">
                <span className="drug-bullet" />
                {current.name}
                <span className="separator">·</span>
                {current.category}
              </span>
            </div>
            <div className="period-select">
              <Clock3 size={15} />
              <select
                aria-label="Reporting period"
                value={period}
                onChange={(e) => setPeriod(e.target.value)}
              >
                <option>5 years</option>
                <option>12 months</option>
                <option>3 years</option>
              </select>
              <ChevronDown size={13} />
            </div>
          </div>
          {dossier.isError && (
            <div className="alert-error">
              <AlertCircle size={17} /> Unable to load source data. Check the
              API service and retry.{" "}
              <button onClick={() => dossier.refetch()}>Retry</button>
            </div>
          )}
          <div className="metric-grid">
            <Metric
              title="FAERS report count"
              value={money(totalEvents)}
              hint="Count not supplied by reaction query"
              icon={Activity}
              tone="blue"
              status={statusLabel(dossier.data?.sources?.faers)}
            />
            <Metric
              title="Label records"
              value={money(dossier.data?.sources?.labels?.count)}
              hint="Submitted labeling records"
              icon={BookOpen}
              tone="teal"
              status={statusLabel(dossier.data?.sources?.labels)}
            />
            <Metric
              title="Recall records"
              value={money(dossier.data?.sources?.recalls?.count)}
              hint="Matching enforcement records"
              icon={ShieldAlert}
              tone="amber"
              status={statusLabel(dossier.data?.sources?.recalls)}
            />
            <Metric
              title="Current shortages"
              value={money(dossier.data?.sources?.shortages?.count)}
              hint="Ingredient matches · verify presentation"
              icon={AlertCircle}
              tone="rose"
              status={statusLabel(dossier.data?.sources?.shortages)}
            />
          </div>
          <div className="content-grid">
            <section className="panel trend-panel">
              <div className="panel-head">
                <div>
                  <h3>Most reported reactions</h3>
                  <p>
                    FAERS reports mentioning {current.name} ·{" "}
                    {period.toLowerCase()}
                  </p>
                </div>
                <button
                  className="icon"
                  aria-label="Filter reactions"
                  aria-pressed={reactionFilter}
                  onClick={() => {
                    setReactionFilter((x) => !x);
                    setReactionTerm("");
                  }}
                >
                  <SlidersHorizontal size={16} />
                </button>
              </div>
              {reactionFilter && (
                <div className="reaction-filter">
                  <Filter size={14} />
                  <input
                    aria-label="Filter reaction terms"
                    value={reactionTerm}
                    onChange={(e) => setReactionTerm(e.target.value)}
                    placeholder="Filter reaction terms"
                  />
                  <button
                    className="text-button"
                    onClick={() => {
                      setReactionTerm("");
                      setReactionFilter(false);
                    }}
                  >
                    Clear
                  </button>
                </div>
              )}
              {reactions.length ? (
                <>
                  <div className="chart-legend">
                    <span>
                      <i className="legend-blue" />
                      Reports
                    </span>
                    <span className="chart-note">
                      Counts are not incidence rates
                    </span>
                  </div>
                  <div className="reaction-list">
                    {displayedReactions.map((r: any, i: number) => (
                      <div className="reaction" key={r.term || i}>
                        <span className="reaction-rank">
                          {String(i + 1).padStart(2, "0")}
                        </span>
                        <span className="reaction-name">{r.term}</span>
                        <div className="bar-track">
                          <i
                            style={{
                              width: `${Math.max(4, (r.count / reactions[0].count) * 100)}%`,
                            }}
                          />
                        </div>
                        <b>{money(r.count)}</b>
                      </div>
                    ))}
                    {!displayedReactions.length && (
                      <div className="suggestion-empty">
                        No reaction term matches this filter.
                      </div>
                    )}
                  </div>
                  <p className="source-note">
                    <span className="source-link">
                      FDA Adverse Event Reporting System
                    </span>
                    <span>·</span> Retrieved{" "}
                    {dossier.data?.generatedAt
                      ? new Date(dossier.data.generatedAt).toLocaleString()
                      : ""}
                  </p>
                </>
              ) : (
                <EmptyData
                  loading={dossier.isLoading}
                  error={dossier.data?.sources?.faers?.error}
                  text="No reaction data available for this ingredient and period."
                />
              )}
            </section>
            <section className="panel change-panel">
              <div className="panel-head">
                <div>
                  <h3>Regulatory activity</h3>
                  <p>Latest source records for this ingredient</p>
                </div>
                <button
                  className="text-button"
                  onClick={() => navigate("Label changes")}
                >
                  View all <ChevronRight size={14} />
                </button>
              </div>
              {labels.slice(0, 3).map((l: any, i: number) => (
                <div className="activity-item" key={l.id || i}>
                  <span className="activity-icon blue">
                    <FileCheck2 size={16} />
                  </span>
                  <div>
                    <b>
                      {l.openfda?.brand_name?.[0] ||
                        l.openfda?.generic_name?.[0] ||
                        current.name}{" "}
                      label record
                    </b>
                    <p>
                      Effective {l.effective_time || "date unavailable"} ·{" "}
                      {l.openfda?.manufacturer_name?.[0] || "Labeling record"}
                    </p>
                    <a
                      href={
                        l.openfda?.spl_set_id?.[0]
                          ? `https://dailymed.nlm.nih.gov/dailymed/drugInfo.cfm?setid=${l.openfda.spl_set_id[0]}`
                          : dossier.data?.sources.labels.url
                      }
                      target="_blank"
                      rel="noreferrer"
                    >
                      Open original source <ArrowUpRight size={12} />
                    </a>
                  </div>
                </div>
              ))}
              {recalls.slice(0, 2).map((r: any, i: number) => (
                <div className="activity-item" key={r.event_id || i}>
                  <span className="activity-icon amber">
                    <ShieldAlert size={16} />
                  </span>
                  <div>
                    <b>
                      {r.recall_number || "Enforcement record"} ·{" "}
                      {r.classification || "Recall notice"}
                    </b>
                    <p>
                      {r.status || "Status not specified"} ·{" "}
                      {r.recall_initiation_date || "Date unavailable"}
                    </p>
                    <a
                      href={dossier.data?.sources.recalls.url}
                      target="_blank"
                      rel="noreferrer"
                    >
                      FDA enforcement database <ArrowUpRight size={12} />
                    </a>
                  </div>
                </div>
              ))}
              {!labels.length && !recalls.length && (
                <EmptyData
                  loading={dossier.isLoading}
                  error={
                    dossier.data?.sources?.labels?.error ||
                    dossier.data?.sources?.recalls?.error
                  }
                  text="No matching regulatory records were returned."
                />
              )}
              <div className="source-summary">
                <span>
                  <i className="status-dot" /> {sourceCount} of {sourceTotal}{" "}
                  sources responded
                </span>
                <button onClick={() => navigate("Data quality")}>
                  Source status <ChevronRight size={13} />
                </button>
              </div>
            </section>
          </div>
          <div className="bottom-grid">
            <section className="panel records-panel">
              <div className="panel-head">
                <div>
                  <h3>Shortage monitoring</h3>
                  <p>FDA shortage records mentioning {current.name}</p>
                </div>
                <span className="tiny-badge">FDA DATA</span>
              </div>
              {shortages.slice(0, 3).map((s: any, i: number) => (
                <div className="record-row" key={i}>
                  <span className="record-marker amber" />
                  <div>
                    <b>{s.product_name || current.name}</b>
                    <small>
                      {s.status ||
                        s.update_date ||
                        "See source for current status"}
                    </small>
                  </div>
                  <a
                    href={dossier.data?.sources.shortages.url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Source <ArrowUpRight size={12} />
                  </a>
                </div>
              ))}
              {!shortages.length && (
                <EmptyData
                  loading={dossier.isLoading}
                  error={dossier.data?.sources?.shortages?.error}
                  text="No matching shortage record returned."
                />
              )}
            </section>
            <section className="panel records-panel">
              <div className="panel-head">
                <div>
                  <h3>Approval history</h3>
                  <p>Drugs@FDA records mentioning {current.name}</p>
                </div>
                <span className="tiny-badge">FDA DATA</span>
              </div>
              {approvals.slice(0, 3).map((a: any, i: number) => (
                <div className="record-row" key={i}>
                  <span className="record-marker teal" />
                  <div>
                    <b>
                      {a.products?.[0]?.brand_name ||
                        a.application_number ||
                        current.name}
                    </b>
                    <small>
                      {a.application_number || "Application"} ·{" "}
                      {a.sponsor_name || "Sponsor not specified"}
                    </small>
                  </div>
                  <a
                    href={dossier.data?.sources.approvals.url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Source <ArrowUpRight size={12} />
                  </a>
                </div>
              ))}
              {!approvals.length && (
                <EmptyData
                  loading={dossier.isLoading}
                  error={dossier.data?.sources?.approvals?.error}
                  text="No matching approval records returned."
                />
              )}
            </section>
          </div>
          <footer>
            <span>
              <Shield size={13} /> PharmaLens evidence workspace
            </span>
            <span>
              Public regulatory data can be incomplete or delayed. Review
              original records before operational decisions.
            </span>
            <a href="https://open.fda.gov/" target="_blank" rel="noreferrer">
              About our sources <ArrowUpRight size={12} />
            </a>
          </footer>
        </div>
      </main>
    </div>
  );
}
function statusLabel(source?: Evidence) {
  if (!source) return "Pending";
  if (source.status === "stale") return "Stale";
  if (source.status === "unavailable") return "Unavailable";
  if (source.status === "no_matching_records") return "No matches";
  if (source.status === "available") return "Current";
  return "Pending";
}
function Metric({
  title,
  value,
  hint,
  icon: Icon,
  tone,
  status,
}: {
  title: string;
  value: string;
  hint: string;
  icon: any;
  tone: string;
  status: string;
}) {
  return (
    <div className="metric-card">
      <div className="metric-top">
        <span>{title}</span>
        <span className={`metric-icon ${tone}`}>
          <Icon size={17} />
        </span>
      </div>
      <div className="metric-value">{value}</div>
      <div className="metric-foot">
        <span>{hint}</span>
        <small>
          <i
            className={
              status === "Unavailable" || status === "Stale"
                ? "status-dot muted"
                : "status-dot"
            }
          />
          {status}
        </small>
      </div>
    </div>
  );
}
function EmptyData({
  loading,
  error,
  text,
}: {
  loading: boolean;
  error?: string;
  text: string;
}) {
  return (
    <div className="empty-data">
      {loading ? (
        <>
          <span className="loader" />
          <b>Retrieving public records</b>
          <small>Source queries are bounded and may take a moment.</small>
        </>
      ) : error ? (
        <>
          <AlertCircle size={18} />
          <b>Source unavailable</b>
          <small>{error}</small>
        </>
      ) : (
        <>
          <Database size={18} />
          <b>No records returned</b>
          <small>{text}</small>
        </>
      )}
    </div>
  );
}
