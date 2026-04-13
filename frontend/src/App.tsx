import { useState, useEffect } from "react";
import {
  BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer
} from "recharts";

const API = "http://localhost:8080/api";

type BenchmarkResult = {
  query_name: string;
  version: "unoptimized" | "optimized";
  duration_ms: number;
  explain_output: string;
  run_at: string;
};

type QueryInfo = {
  name: string;
  description: string;
  unoptimized: string;
  optimized: string;
};

type ChartDataPoint = {
  name: string;
  unoptimized: number;
  optimized: number;
  improvement: string;
};

const QUERY_LABELS: Record<string, string> = {
  user_feed: "User Feed",
  follower_count: "Follower Count",
  top_posts_by_engagement: "Top Posts",
  user_search: "User Search",
  posts_by_date_range: "Posts by Date",
};

export default function App() {
  const [results, setResults] = useState<BenchmarkResult[]>([]);
  const [queries, setQueries] = useState<QueryInfo[]>([]);
  const [selectedQuery, setSelectedQuery] = useState<string | null>(null);
  const [running, setRunning] = useState(false);
  const [activeTab, setActiveTab] = useState<"dashboard" | "queries">("dashboard");

  useEffect(() => {
    fetchResults();
    fetchQueries();
  }, []);

  const fetchResults = async () => {
    try {
      const res = await fetch(`${API}/benchmarks/results`);
      const data = await res.json();
      setResults(data.results || []);
    } catch (e) {
      console.error("Failed to fetch results", e);
    }
  };

  const fetchQueries = async () => {
    try {
      const res = await fetch(`${API}/benchmarks/queries`);
      const data = await res.json();
      setQueries(data.queries || []);
    } catch (e) {
      console.error("Failed to fetch queries", e);
    }
  };

  const runBenchmarks = async () => {
    setRunning(true);
    try {
      await fetch(`${API}/benchmarks/run`, { method: "POST" });
      await fetchResults();
    } catch (e) {
      console.error("Failed to run benchmarks", e);
    }
    setRunning(false);
  };

  const buildChartData = (): ChartDataPoint[] => {
    const grouped: Record<string, Partial<ChartDataPoint>> = {};
    for (const r of results) {
      if (!grouped[r.query_name]) grouped[r.query_name] = { name: QUERY_LABELS[r.query_name] || r.query_name };
      if (r.version === "unoptimized") grouped[r.query_name].unoptimized = r.duration_ms;
      if (r.version === "optimized") grouped[r.query_name].optimized = r.duration_ms;
    }
    return Object.values(grouped).map((d) => ({
      ...d,
      improvement: d.unoptimized && d.optimized
        ? `${Math.round(d.unoptimized / d.optimized)}x faster`
        : "—",
    })) as ChartDataPoint[];
  };

  const getExplain = (queryName: string, version: string) =>
    results.find((r) => r.query_name === queryName && r.version === version)?.explain_output || "No data yet. Run benchmarks first.";

  const selectedQueryInfo = queries.find((q) => q.name === selectedQuery);
  const chartData = buildChartData();

  const totalImprovement = chartData.reduce((acc, d) => {
    if (d.unoptimized && d.optimized) acc.push(Math.round(d.unoptimized / d.optimized));
    return acc;
  }, [] as number[]);
  const avgImprovement = totalImprovement.length
    ? Math.round(totalImprovement.reduce((a, b) => a + b, 0) / totalImprovement.length)
    : 0;

  return (
    <div style={{ fontFamily: "Inter, sans-serif", background: "#0f172a", minHeight: "100vh", color: "#e2e8f0" }}>
      {/* Header */}
      <div style={{ background: "#1e293b", borderBottom: "1px solid #334155", padding: "16px 32px", display: "flex", alignItems: "center", justifyContent: "space-between" }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 22, fontWeight: 700, color: "#f8fafc" }}>
            🗄️ SQL Query Optimization Lab
          </h1>
          <p style={{ margin: "4px 0 0", fontSize: 13, color: "#94a3b8" }}>
            Social media dataset · 1M+ rows · PostgreSQL 15
          </p>
        </div>
        <button
          onClick={runBenchmarks}
          disabled={running}
          style={{
            background: running ? "#334155" : "#3b82f6",
            color: "white",
            border: "none",
            borderRadius: 8,
            padding: "10px 20px",
            fontSize: 14,
            fontWeight: 600,
            cursor: running ? "not-allowed" : "pointer",
          }}
        >
          {running ? "⏳ Running..." : "▶ Run Benchmarks"}
        </button>
      </div>

      {/* Tabs */}
      <div style={{ display: "flex", gap: 0, padding: "0 32px", background: "#1e293b", borderBottom: "1px solid #334155" }}>
        {(["dashboard", "queries"] as const).map((tab) => (
          <button
            key={tab}
            onClick={() => setActiveTab(tab)}
            style={{
              background: "none",
              border: "none",
              borderBottom: activeTab === tab ? "2px solid #3b82f6" : "2px solid transparent",
              color: activeTab === tab ? "#3b82f6" : "#94a3b8",
              padding: "12px 20px",
              fontSize: 14,
              fontWeight: 600,
              cursor: "pointer",
              textTransform: "capitalize",
            }}
          >
            {tab}
          </button>
        ))}
      </div>

      <div style={{ padding: "24px 32px" }}>
        {activeTab === "dashboard" && (
          <>
            {/* Summary cards */}
            <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 16, marginBottom: 28 }}>
              {[
                { label: "Queries Benchmarked", value: chartData.length || "—", color: "#3b82f6" },
                { label: "Avg Speedup", value: avgImprovement ? `${avgImprovement}x` : "—", color: "#10b981" },
                { label: "Dataset Size", value: "1M+ rows", color: "#f59e0b" },
              ].map((card) => (
                <div key={card.label} style={{ background: "#1e293b", borderRadius: 12, padding: "20px 24px", border: "1px solid #334155" }}>
                  <div style={{ fontSize: 13, color: "#94a3b8", marginBottom: 8 }}>{card.label}</div>
                  <div style={{ fontSize: 32, fontWeight: 700, color: card.color }}>{card.value}</div>
                </div>
              ))}
            </div>

            {/* Bar chart */}
            <div style={{ background: "#1e293b", borderRadius: 12, padding: 24, border: "1px solid #334155", marginBottom: 28 }}>
              <h2 style={{ margin: "0 0 20px", fontSize: 16, fontWeight: 600, color: "#f1f5f9" }}>
                Query Duration: Before vs After Optimization
              </h2>
              {chartData.length === 0 ? (
                <div style={{ textAlign: "center", padding: 40, color: "#64748b" }}>
                  No results yet. Click "Run Benchmarks" to start.
                </div>
              ) : (
                <ResponsiveContainer width="100%" height={320}>
                  <BarChart data={chartData} margin={{ top: 5, right: 20, left: 0, bottom: 5 }}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                    <XAxis dataKey="name" tick={{ fill: "#94a3b8", fontSize: 12 }} />
                    <YAxis tick={{ fill: "#94a3b8", fontSize: 12 }} label={{ value: "ms", fill: "#64748b", angle: -90, position: "insideLeft" }} />
                    <Tooltip
                      contentStyle={{ background: "#0f172a", border: "1px solid #334155", borderRadius: 8 }}
                      labelStyle={{ color: "#f1f5f9" }}
                    />
                    <Legend wrapperStyle={{ color: "#94a3b8" }} />
                    <Bar dataKey="unoptimized" name="Unoptimized (ms)" fill="#ef4444" radius={[4, 4, 0, 0]} />
                    <Bar dataKey="optimized" name="Optimized (ms)" fill="#10b981" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </div>

            {/* Results table */}
            {chartData.length > 0 && (
              <div style={{ background: "#1e293b", borderRadius: 12, border: "1px solid #334155", overflow: "hidden" }}>
                <table style={{ width: "100%", borderCollapse: "collapse" }}>
                  <thead>
                    <tr style={{ background: "#0f172a" }}>
                      {["Query", "Before (ms)", "After (ms)", "Speedup", "EXPLAIN"].map((h) => (
                        <th key={h} style={{ padding: "12px 16px", textAlign: "left", fontSize: 13, fontWeight: 600, color: "#64748b", borderBottom: "1px solid #334155" }}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {chartData.map((row) => (
                      <tr key={row.name} style={{ borderBottom: "1px solid #1e293b" }}>
                        <td style={{ padding: "12px 16px", fontSize: 14, color: "#f1f5f9", fontWeight: 500 }}>{row.name}</td>
                        <td style={{ padding: "12px 16px", fontSize: 14, color: "#ef4444" }}>{row.unoptimized?.toFixed(1) ?? "—"}</td>
                        <td style={{ padding: "12px 16px", fontSize: 14, color: "#10b981" }}>{row.optimized?.toFixed(1) ?? "—"}</td>
                        <td style={{ padding: "12px 16px" }}>
                          <span style={{ background: "#064e3b", color: "#34d399", borderRadius: 6, padding: "2px 8px", fontSize: 12, fontWeight: 700 }}>
                            {row.improvement}
                          </span>
                        </td>
                        <td style={{ padding: "12px 16px" }}>
                          <button
                            onClick={() => { setSelectedQuery(Object.keys(QUERY_LABELS).find(k => QUERY_LABELS[k] === row.name) || null); setActiveTab("queries"); }}
                            style={{ background: "#334155", border: "none", color: "#94a3b8", borderRadius: 6, padding: "4px 10px", fontSize: 12, cursor: "pointer" }}
                          >
                            View →
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}

        {activeTab === "queries" && (
          <div style={{ display: "grid", gridTemplateColumns: "240px 1fr", gap: 20 }}>
            {/* Sidebar */}
            <div style={{ background: "#1e293b", borderRadius: 12, border: "1px solid #334155", padding: 8, height: "fit-content" }}>
              {queries.map((q) => (
                <button
                  key={q.name}
                  onClick={() => setSelectedQuery(q.name)}
                  style={{
                    display: "block",
                    width: "100%",
                    textAlign: "left",
                    background: selectedQuery === q.name ? "#1d4ed8" : "none",
                    border: "none",
                    borderRadius: 8,
                    padding: "10px 12px",
                    color: selectedQuery === q.name ? "white" : "#94a3b8",
                    fontSize: 13,
                    fontWeight: 500,
                    cursor: "pointer",
                    marginBottom: 2,
                  }}
                >
                  {QUERY_LABELS[q.name] || q.name}
                </button>
              ))}
            </div>

            {/* Query detail */}
            {selectedQueryInfo ? (
              <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
                <div style={{ background: "#1e293b", borderRadius: 12, border: "1px solid #334155", padding: 20 }}>
                  <h2 style={{ margin: "0 0 8px", fontSize: 18, color: "#f8fafc" }}>{QUERY_LABELS[selectedQueryInfo.name]}</h2>
                  <p style={{ margin: 0, color: "#94a3b8", fontSize: 14 }}>{selectedQueryInfo.description}</p>
                </div>

                {[
                  { label: "❌ Unoptimized Query", sql: selectedQueryInfo.unoptimized, explain: getExplain(selectedQueryInfo.name, "unoptimized"), color: "#ef4444" },
                  { label: "✅ Optimized Query", sql: selectedQueryInfo.optimized, explain: getExplain(selectedQueryInfo.name, "optimized"), color: "#10b981" },
                ].map(({ label, sql, explain, color }) => (
                  <div key={label} style={{ background: "#1e293b", borderRadius: 12, border: `1px solid #334155`, overflow: "hidden" }}>
                    <div style={{ background: "#0f172a", padding: "10px 16px", borderBottom: "1px solid #334155", fontSize: 13, fontWeight: 600, color }}>
                      {label}
                    </div>
                    <div style={{ padding: 16 }}>
                      <pre style={{ margin: 0, fontSize: 12, color: "#93c5fd", background: "#0f172a", padding: 12, borderRadius: 8, overflowX: "auto" }}>{sql.trim()}</pre>
                      <div style={{ marginTop: 12, fontSize: 12, fontWeight: 600, color: "#64748b", marginBottom: 6 }}>EXPLAIN ANALYZE OUTPUT</div>
                      <pre style={{ margin: 0, fontSize: 11, color: "#94a3b8", background: "#020617", padding: 12, borderRadius: 8, overflowX: "auto", maxHeight: 200, overflowY: "auto" }}>{explain}</pre>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div style={{ display: "flex", alignItems: "center", justifyContent: "center", color: "#64748b", fontSize: 14 }}>
                Select a query to view details
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
