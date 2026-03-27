import React, { useState, useEffect, useRef, useMemo } from 'react';
import { apiClient } from '../api/client';
import { DevDatetimePicker, normalizeCreatedRange } from './DevDatetimePicker';

/** Values aligned with dev dataset `type` filter (column or synthetic table match). */
const DATASET_TYPE_OPTIONS: string[] = [
  'attachment',
  'bug',
  'channel',
  'comment',
  'epic',
  'feature',
  'issue',
  'message',
  'notification',
  'pull_request',
  'reaction',
  'story',
  'task',
  'user',
  'work_item',
].sort((a, b) => a.localeCompare(b));

const DEFAULT_SOURCE_OPTIONS = ['caravela', 'github', 'gitlab', 'gmail', 'jira', 'slack', 'zapier', 'n8n', 'mcp'];

function formatFilterLabel(value: string) {
  return value.replace(/_/g, ' ');
}

function formatBytes(n: number) {
  if (n < 1024) return `${n} B`;
  const kb = n / 1024;
  if (kb < 1024) return `${kb.toFixed(1)} KiB`;
  const mb = kb / 1024;
  return `${mb.toFixed(1)} MiB`;
}

export function DevMode() {
  const [activeTab, setActiveTab] = useState<'logs' | 'dataset'>('dataset');
  
  // Logs State
  const [logs, setLogs] = useState<string>('Loading logs...');
  const logsEndRef = useRef<HTMLDivElement>(null);
  const [autoScroll, setAutoScroll] = useState(true);
  const [logsTruncated, setLogsTruncated] = useState(false);
  const [logTotalBytes, setLogTotalBytes] = useState(0);
  const [clearingLogs, setClearingLogs] = useState(false);

  // Dataset State
  const [tables, setTables] = useState<string[]>([]);
  const [selectedTable, setSelectedTable] = useState<string>('all');
  const [tableData, setTableData] = useState<any[]>([]);
  const [filterType, setFilterType] = useState('');
  const [filterSource, setFilterSource] = useState('');
  const [filterDateFrom, setFilterDateFrom] = useState('');
  const [filterDateTo, setFilterDateTo] = useState('');
  const [page, setPage] = useState(0);
  const [datasetTotal, setDatasetTotal] = useState(0);
  const [loadingDataset, setLoadingDataset] = useState(false);
  const [expandedRows, setExpandedRows] = useState<Record<number, boolean>>({});
  const [sourceOptions, setSourceOptions] = useState<string[]>(() => [...DEFAULT_SOURCE_OPTIONS].sort());

  const limit = 50;

  // Poll logs
  useEffect(() => {
    let interval: ReturnType<typeof setInterval>;
    if (activeTab === 'logs') {
      const fetchLogs = async () => {
        try {
          const res = await apiClient.getDevLogs();
          setLogs(res.logs || 'No logs available yet. Make sure caravela-ai.log is created.');
          setLogsTruncated(res.truncated ?? false);
          setLogTotalBytes(res.total_bytes ?? 0);
        } catch (error) {
          console.error("Failed to fetch logs:", error);
          setLogs("Error fetching logs.");
        }
      };
      fetchLogs();
      interval = setInterval(fetchLogs, 2000);
    }
    return () => clearInterval(interval);
  }, [activeTab]);

  const handleClearLogs = async () => {
    if (!window.confirm('Delete all log files (including rotated backups)?')) return;
    setClearingLogs(true);
    try {
      await apiClient.deleteDevLogs();
      setLogs('Logs cleared. New output will appear here.');
      setLogsTruncated(false);
      setLogTotalBytes(0);
    } catch (error) {
      console.error('Failed to clear logs:', error);
      setLogs('Error clearing logs.');
    } finally {
      setClearingLogs(false);
    }
  };

  // Autoscroll logs
  useEffect(() => {
    if (activeTab === 'logs' && autoScroll && logsEndRef.current) {
      logsEndRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [logs, activeTab, autoScroll]);

  // Fetch Tables
  useEffect(() => {
    if (activeTab === 'dataset' && tables.length === 0) {
      const fetchTables = async () => {
        try {
          const res = await apiClient.getDevTables();
          setTables(res.tables || []);
        } catch (error) {
          console.error("Failed to fetch tables", error);
        }
      };
      fetchTables();
    }
  }, [activeTab]);

  // Source filter options: registered services + common integration types
  useEffect(() => {
    if (activeTab !== 'dataset') return;
    let cancelled = false;
    apiClient
      .getServices()
      .then((res) => {
        const set = new Set<string>(DEFAULT_SOURCE_OPTIONS);
        for (const s of res.services ?? []) {
          const t = s.type?.trim();
          if (t) set.add(t);
        }
        if (!cancelled) setSourceOptions([...set].sort((a, b) => a.localeCompare(b)));
      })
      .catch(() => {
        if (!cancelled) setSourceOptions([...DEFAULT_SOURCE_OPTIONS].sort((a, b) => a.localeCompare(b)));
      });
    return () => {
      cancelled = true;
    };
  }, [activeTab]);

  // Fetch Table Data
  useEffect(() => {
    if (activeTab === 'dataset' && selectedTable) {
      const fetchData = async () => {
        setLoadingDataset(true);
        try {
          const offset = page * limit;
          const filters: {
            type?: string;
            source?: string;
            created_at_after?: string;
            created_at_before?: string;
          } = {};
          const tt = filterType.trim();
          const ss = filterSource.trim();
          if (tt) filters.type = tt;
          if (ss) filters.source = ss;
          const { from: effFrom, to: effTo } = normalizeCreatedRange(filterDateFrom, filterDateTo);
          if (effFrom) {
            const d = new Date(effFrom);
            if (!Number.isNaN(d.getTime())) filters.created_at_after = d.toISOString();
          }
          if (effTo) {
            const d = new Date(effTo);
            if (!Number.isNaN(d.getTime())) filters.created_at_before = d.toISOString();
          }
          const filterArg = Object.keys(filters).length ? filters : undefined;
          const res = await apiClient.getDevTableData(selectedTable, limit, offset, filterArg);
          setTableData(res.data || []);
          setDatasetTotal(typeof res.total === 'number' ? res.total : 0);
          setExpandedRows({});
        } catch (error) {
          console.error(`Failed to fetch dataset for table ${selectedTable}:`, error);
          setTableData([]);
          setDatasetTotal(0);
        } finally {
          setLoadingDataset(false);
        }
      };
      fetchData();
    }
  }, [activeTab, selectedTable, page, filterType, filterSource, filterDateFrom, filterDateTo]);

  useEffect(() => {
    const maxPage = datasetTotal === 0 ? 0 : Math.max(0, Math.ceil(datasetTotal / limit) - 1);
    if (page > maxPage) setPage(maxPage);
  }, [datasetTotal, limit, page]);

  const toggleRow = (index: number) => {
    setExpandedRows(prev => ({
      ...prev,
      [index]: !prev[index]
    }));
  };

  const getPreviewColumns = (row: any) => {
    const keys = Object.keys(row || {}).filter(
      k => k !== 'config' && k !== 'metadata' && k !== 'custom_settings'
    );
    const rest = keys.filter(k => k !== '_entity');
    const ordered = keys.includes('_entity') ? ['_entity', ...rest.slice(0, 4)] : rest.slice(0, 5);
    return ordered;
  };

  const columnHeaderLabel = (col: string) =>
    col === '_entity' ? 'Entity' : col.replace(/_/g, ' ');

  const isAllTablesView = selectedTable === 'all';

  const sourceSelectOptions = useMemo(() => {
    const set = new Set(sourceOptions);
    const cur = filterSource.trim();
    if (cur) set.add(cur);
    return [...set].sort((a, b) => a.localeCompare(b));
  }, [sourceOptions, filterSource]);

  const datasetTotalPages = datasetTotal === 0 ? 1 : Math.ceil(datasetTotal / limit);
  const canGoNextDatasetPage = (page + 1) * limit < datasetTotal;

  /** Single-table view: same column keys for header and every row (avoids misaligned cells). */
  const singleTableColumns =
    !isAllTablesView && tableData.length > 0 ? getPreviewColumns(tableData[0]) : null;

  const prettifyRow = (row: any) => {
    if (!row) return row;
    const newRow = { ...row };
    for (const key in newRow) {
      if (typeof newRow[key] === 'string' && (newRow[key].startsWith('{') || newRow[key].startsWith('['))) {
        try {
          newRow[key] = JSON.parse(newRow[key]);
        } catch (e) {
          // leave as string if it fails to parse
        }
      }
    }
    return newRow;
  };

  return (
    <div className="h-full flex flex-col pt-4">
      {/* Dev Mode Inner Tabs */}
      <div className="flex border-b border-border mb-4 px-4 space-x-2">
        <button
          onClick={() => setActiveTab('dataset')}
          className={`px-4 py-2 text-sm font-medium transition-all ${
            activeTab === 'dataset'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          Dataset
        </button>
        <button
          onClick={() => setActiveTab('logs')}
          className={`px-4 py-2 text-sm font-medium transition-all ${
            activeTab === 'logs'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          Activity Logs
        </button>
      </div>

      {/* Content Area */}
      <div className="flex-1 overflow-hidden px-4 pb-4">
        {activeTab === 'logs' && (
          <div className="h-full flex flex-col bg-[#0d1117] rounded-lg border border-border p-2">
            <div className="flex flex-wrap items-center justify-between gap-2 p-2 border-b border-border/50 mb-2">
              <div className="text-xs text-muted-foreground min-w-0">
                {logTotalBytes > 0 && (
                  <span>Logs on disk: {formatBytes(logTotalBytes)}</span>
                )}
                {logsTruncated && (
                  <span className="text-amber-500/90 ml-2">Preview truncated (older logs omitted).</span>
                )}
              </div>
              <div className="flex items-center gap-3 shrink-0">
                <button
                  type="button"
                  onClick={handleClearLogs}
                  disabled={clearingLogs}
                  className="px-3 py-1 text-xs rounded-md border border-border bg-[#0d1117] hover:bg-muted text-foreground disabled:opacity-50 transition-colors"
                >
                  {clearingLogs ? 'Clearing…' : 'Clear logs'}
                </button>
                <label className="flex items-center text-xs text-muted-foreground cursor-pointer">
                  <input
                    type="checkbox"
                    className="mr-2"
                    checked={autoScroll}
                    onChange={(e) => setAutoScroll(e.target.checked)}
                  />
                  Auto-scroll
                </label>
              </div>
            </div>
            <div className="flex-1 overflow-y-auto font-mono text-xs text-gray-300 p-2 break-all whitespace-pre-wrap">
              {logs}
              <div ref={logsEndRef} />
            </div>
          </div>
        )}

        {activeTab === 'dataset' && (
          <div className="h-full flex flex-col space-y-4">
            <div className="flex flex-col gap-3">
              <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center space-x-3">
                <span className="text-sm font-medium whitespace-nowrap">Table:</span>
                <select 
                  value={selectedTable}
                  onChange={(e) => {
                    setSelectedTable(e.target.value);
                    setPage(0);
                  }}
                  className="bg-[#0d1117] border border-border rounded-md px-3 py-1.5 text-sm text-foreground focus:outline-none focus:border-caravela-teal transition-colors min-w-[140px]"
                >
                  <option value="all">All</option>
                  {tables.map(t => (
                    <option key={t} value={t}>{t}</option>
                  ))}
                </select>
              </div>

              <div className="flex items-center space-x-2">
                <button 
                  onClick={() => setPage(p => Math.max(0, p - 1))}
                  disabled={page === 0}
                  className="px-3 py-1.5 bg-[#0d1117] hover:bg-muted border border-border text-foreground rounded-md disabled:opacity-50 text-sm transition-colors"
                >
                  Prev
                </button>
                <span className="text-sm text-muted-foreground mx-2 whitespace-nowrap">
                  Page {page + 1} of {datasetTotalPages}
                </span>
                <button 
                  onClick={() => setPage(p => p + 1)}
                  disabled={!canGoNextDatasetPage}
                  className="px-3 py-1.5 bg-[#0d1117] hover:bg-muted border border-border text-foreground rounded-md disabled:opacity-50 text-sm transition-colors"
                >
                  Next
                </button>
              </div>
            </div>

              <div className="flex flex-wrap items-end gap-3 text-sm">
                <label className="flex flex-col gap-1 min-w-[200px]">
                  <span className="text-muted-foreground text-xs">From (created)</span>
                  <DevDatetimePicker
                    value={filterDateFrom}
                    onChange={(v) => {
                      const { from, to } = normalizeCreatedRange(v, filterDateTo);
                      setFilterDateFrom(from);
                      setFilterDateTo(to);
                      setPage(0);
                    }}
                    placeholder="Start date & time"
                  />
                </label>
                <label className="flex flex-col gap-1 min-w-[200px]">
                  <span className="text-muted-foreground text-xs">To (created)</span>
                  <DevDatetimePicker
                    value={filterDateTo}
                    onChange={(v) => {
                      const { from, to } = normalizeCreatedRange(filterDateFrom, v);
                      setFilterDateFrom(from);
                      setFilterDateTo(to);
                      setPage(0);
                    }}
                    placeholder="End date & time"
                  />
                </label>
                <label className="flex flex-col gap-1 min-w-[160px]">
                  <span className="text-muted-foreground text-xs">Type</span>
                  <select
                    value={filterType}
                    onChange={(e) => {
                      setFilterType(e.target.value);
                      setPage(0);
                    }}
                    className="bg-[#0d1117] border border-border rounded-md px-2 py-1.5 text-sm text-foreground focus:outline-none focus:border-caravela-teal transition-colors"
                  >
                    <option value="">Any</option>
                    {DATASET_TYPE_OPTIONS.map((t) => (
                      <option key={t} value={t}>
                        {formatFilterLabel(t)}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="flex flex-col gap-1 min-w-[160px]">
                  <span className="text-muted-foreground text-xs">Source</span>
                  <select
                    value={filterSource}
                    onChange={(e) => {
                      setFilterSource(e.target.value);
                      setPage(0);
                    }}
                    className="bg-[#0d1117] border border-border rounded-md px-2 py-1.5 text-sm text-foreground focus:outline-none focus:border-caravela-teal transition-colors"
                  >
                    <option value="">Any</option>
                    {sourceSelectOptions.map((s) => (
                      <option key={s} value={s}>
                        {s}
                      </option>
                    ))}
                  </select>
                </label>
              </div>
            </div>

            <div className="flex-1 overflow-hidden rounded-lg border border-border bg-card">
              {loadingDataset ? (
                <div className="flex items-center justify-center h-full text-muted-foreground text-sm">Loading dataset...</div>
              ) : tableData.length === 0 ? (
                <div className="flex items-center justify-center h-full text-muted-foreground text-sm">No records found.</div>
              ) : (
                <div className="h-full overflow-y-auto">
                  <table className="w-full text-left border-collapse text-sm">
                    <thead className="bg-muted text-muted-foreground sticky top-0 z-10">
                      <tr>
                        <th className="p-3 border-b border-border w-10"></th>
                        {isAllTablesView ? (
                          Array.from({ length: 5 }).map((_, i) => (
                            <th key={i} className="p-3 border-b border-border font-semibold" aria-hidden />
                          ))
                        ) : (
                          singleTableColumns!.map(col => (
                            <th key={col} className="p-3 border-b border-border font-semibold capitalize">
                              {columnHeaderLabel(col)}
                            </th>
                          ))
                        )}
                      </tr>
                    </thead>
                    <tbody>
                      {tableData.map((row, index) => {
                        const isExpanded = expandedRows[index];
                        const previewKeys = isAllTablesView
                          ? Array.from({ length: 5 }, (_, i) => {
                              const keys = getPreviewColumns(row);
                              return keys[i] ?? null;
                            })
                          : singleTableColumns!;
                        const colSpan = previewKeys.length + 1;

                        return (
                          <React.Fragment key={index}>
                            <tr 
                              className="border-b border-border/50 hover:bg-muted/50 cursor-pointer transition-colors"
                              onClick={() => toggleRow(index)}
                            >
                              <td className="p-3 text-center">
                                <span className={`inline-block transition-transform ${isExpanded ? 'rotate-90' : ''}`}>
                                  ▶
                                </span>
                              </td>
                              {previewKeys.map((col, colIdx) => (
                                <td
                                  key={col ?? `empty-${colIdx}`}
                                  className="p-3 truncate max-w-[200px]"
                                >
                                  {col != null && row[col] != null && row[col] !== undefined
                                    ? String(row[col])
                                    : ''}
                                </td>
                              ))}
                            </tr>
                            {isExpanded && (
                              <tr className="bg-muted/30">
                                <td colSpan={colSpan} className="p-4 border-b border-border/50">
                                  <pre className="text-xs font-mono bg-[#0d1117] text-caravela-teal p-4 rounded-lg overflow-x-auto whitespace-pre-wrap">
                                    {JSON.stringify(prettifyRow(row), null, 2)}
                                  </pre>
                                </td>
                              </tr>
                            )}
                          </React.Fragment>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
