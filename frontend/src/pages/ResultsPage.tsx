import { useEffect, useState } from 'react';
import { Link, useLocation, useParams } from 'react-router-dom';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { ApiError, downloadOptimizedMarkdown, downloadOptimizedPdf, downloadReport, getReview, optimizeCV } from '../lib/api';
import type { Review } from '../types/review';

function scoreColor(score: number): string {
  if (score >= 80) return '#16a34a';
  if (score >= 65) return '#2563eb';
  if (score >= 50) return '#d97706';
  return '#dc2626';
}

function ScoreGauge({ score }: { score: number }) {
  const color = scoreColor(score);
  return (
    <div className="flex items-center gap-6">
      <div
        className="flex h-32 w-32 items-center justify-center rounded-full text-4xl font-bold text-white shadow-md"
        style={{ backgroundColor: color }}
      >
        {score}
      </div>
      <div>
        <p className="text-sm uppercase tracking-wide text-slate-500">Overall score</p>
        <p className="text-2xl font-semibold">{score} / 100</p>
      </div>
    </div>
  );
}

function BreakdownChart({ review }: { review: Review }) {
  const data = [
    { name: 'Impact', score: review.breakdown.impact, weight: 25 },
    { name: 'Skills', score: review.breakdown.skillsMatch, weight: 20 },
    { name: 'Experience', score: review.breakdown.experienceRelevance, weight: 20 },
    { name: 'Clarity', score: review.breakdown.clarity, weight: 15 },
    { name: 'ATS', score: review.breakdown.atsFriendliness, weight: 15 },
    { name: 'Structure', score: review.breakdown.structureLength, weight: 5 },
  ];
  return (
    <div className="h-72 w-full">
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data} margin={{ top: 10, right: 10, left: 0, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
          <XAxis dataKey="name" tick={{ fontSize: 12 }} />
          <YAxis domain={[0, 100]} tick={{ fontSize: 12 }} />
          <Tooltip
            formatter={(value: number, _name, entry) => [
              `${value} (weight ${entry.payload.weight}%)`,
              'Score',
            ]}
          />
          <Bar dataKey="score" radius={[4, 4, 0, 0]}>
            {data.map((d) => (
              <Cell key={d.name} fill={scoreColor(d.score)} />
            ))}
          </Bar>
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
}

function Section({ id, title, children }: { id?: string; title: string; children: React.ReactNode }) {
  return (
    <section id={id} className="rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
      <h2 className="mb-4 text-lg font-semibold">{title}</h2>
      {children}
    </section>
  );
}

function List({ items, tone }: { items: string[]; tone: 'pos' | 'neg' }) {
  if (!items.length) return <p className="text-sm text-slate-500">None reported.</p>;
  const dot = tone === 'pos' ? 'bg-green-500' : 'bg-red-500';
  return (
    <ul className="space-y-2">
      {items.map((s, i) => (
        <li key={i} className="flex gap-3 text-sm">
          <span className={`mt-1.5 inline-block h-2 w-2 flex-shrink-0 rounded-full ${dot}`} />
          <span>{s}</span>
        </li>
      ))}
    </ul>
  );
}

function FeedbackList({ review }: { review: Review }) {
  if (!review.actionableFeedback.length)
    return <p className="text-sm text-slate-500">No actionable items.</p>;
  const grouped = new Map<string, typeof review.actionableFeedback>();
  for (const item of review.actionableFeedback) {
    const key = item.section || 'General';
    const list = grouped.get(key) ?? [];
    list.push(item);
    grouped.set(key, list);
  }
  return (
    <div className="space-y-5">
      {Array.from(grouped.entries()).map(([section, items]) => (
        <div key={section}>
          <h3 className="mb-2 text-sm font-semibold uppercase tracking-wide text-slate-500">
            {section}
          </h3>
          <ul className="space-y-3">
            {items.map((it, i) => (
              <li key={i} className="rounded-md border border-slate-200 bg-slate-50 p-3 text-sm">
                <p className="font-medium text-slate-900">Issue: {it.issue}</p>
                <p className="mt-1 text-slate-700">Suggestion: {it.suggestion}</p>
                {it.exampleRewrite && (
                  <p className="mt-2 rounded border-l-2 border-blue-400 bg-white px-3 py-2 font-mono text-xs text-slate-800">
                    {it.exampleRewrite}
                  </p>
                )}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}

function JDPanel({ review }: { review: Review }) {
  if (!review.jdAlignment) {
    return <p className="text-sm text-slate-500">No job description was provided.</p>;
  }
  const { matchedKeywords, missingKeywords, coverage } = review.jdAlignment;
  return (
    <div className="space-y-4">
      <div>
        <p className="text-sm text-slate-500">Keyword coverage</p>
        <p className="text-2xl font-semibold">{Math.round(coverage * 100)}%</p>
      </div>
      <div>
        <p className="mb-2 text-sm font-semibold">Matched keywords</p>
        <div className="flex flex-wrap gap-1.5">
          {matchedKeywords.length === 0 && <span className="text-sm text-slate-500">None</span>}
          {matchedKeywords.map((k) => (
            <span
              key={k}
              className="rounded-full bg-green-100 px-2.5 py-0.5 text-xs font-medium text-green-800"
            >
              {k}
            </span>
          ))}
        </div>
      </div>
      <div>
        <p className="mb-2 text-sm font-semibold">Missing keywords</p>
        <div className="flex flex-wrap gap-1.5">
          {missingKeywords.length === 0 && <span className="text-sm text-slate-500">None</span>}
          {missingKeywords.map((k) => (
            <span
              key={k}
              className="rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-medium text-red-800"
            >
              {k}
            </span>
          ))}
        </div>
      </div>
      {review.jdAlignmentNotes && (
        <p className="rounded-md border border-slate-200 bg-slate-50 p-3 text-sm text-slate-700">
          {review.jdAlignmentNotes}
        </p>
      )}
    </div>
  );
}

function Signals({ review }: { review: Review }) {
  const s = review.deterministicSignals;
  const rows: Array<[string, string]> = [
    ['Pages', String(s.pageCount)],
    ['Words', String(s.wordCount)],
    ['Bullets', String(s.bulletCount)],
    ['Quantified bullets', `${Math.round(s.quantifiedBulletRatio * 100)}%`],
    ['Strong action verbs', `${Math.round(s.strongActionVerbRatio * 100)}%`],
    ['Multi-column suspected', s.suspectedMultiColumn ? 'yes' : 'no'],
    ['Sections detected', s.detectedSections.join(', ') || 'none'],
    ['Email', s.hasEmail ? 'yes' : 'no'],
    ['Phone', s.hasPhone ? 'yes' : 'no'],
    ['LinkedIn', s.hasLinkedIn ? 'yes' : 'no'],
    ['Street address', s.hasStreetAddress ? 'present (consider removing)' : 'not present'],
  ];
  return (
    <div>
      <dl className="grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-2">
        {rows.map(([k, v]) => (
          <div key={k} className="flex justify-between border-b border-slate-100 py-1.5 text-sm">
            <dt className="text-slate-500">{k}</dt>
            <dd className="font-medium text-slate-900">{v}</dd>
          </div>
        ))}
      </dl>
      {s.piiFlags && s.piiFlags.length > 0 && (
        <div className="mt-4 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">
          <strong>PII flags:</strong> {s.piiFlags.join(', ')}
        </div>
      )}
    </div>
  );
}

export default function ResultsPage() {
  const { id = '' } = useParams();
  const location = useLocation();
  const initial = (location.state as { review?: Review } | null)?.review ?? null;
  const [review, setReview] = useState<Review | null>(initial);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(!initial);
  const [downloading, setDownloading] = useState<'md' | 'pdf' | null>(null);
  const [downloadError, setDownloadError] = useState<string | null>(null);
  const [optimizing, setOptimizing] = useState(false);
  const [optimizedText, setOptimizedText] = useState<string | null>(null);
  const [optimizeError, setOptimizeError] = useState<string | null>(null);
  const [optimizedDownloading, setOptimizedDownloading] = useState<'md' | 'pdf' | null>(null);

  async function handleDownload(format: 'md' | 'pdf') {
    if (downloading) return;
    setDownloading(format);
    setDownloadError(null);
    try {
      await downloadReport(id, format);
    } catch (err) {
      console.error('download failed', err);
      if (err instanceof ApiError) setDownloadError(`${err.message} (${err.code})`);
      else setDownloadError(err instanceof Error ? err.message : 'Download failed');
    } finally {
      setDownloading(null);
    }
  }

  async function handleOptimize() {
    if (optimizing) return;
    setOptimizing(true);
    setOptimizeError(null);
    try {
      const text = await optimizeCV(id);
      setOptimizedText(text);
      // Defer scroll until after React commits the newly-rendered section.
      setTimeout(() => {
        document
          .getElementById('optimized-cv')
          ?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      }, 50);
    } catch (err) {
      console.error('optimize failed', err);
      if (err instanceof ApiError) setOptimizeError(`${err.message} (${err.code})`);
      else setOptimizeError(err instanceof Error ? err.message : 'Optimization failed');
    } finally {
      setOptimizing(false);
    }
  }

  async function handleOptimizedDownload(format: 'md' | 'pdf') {
    if (!optimizedText || optimizedDownloading) return;
    setOptimizedDownloading(format);
    setOptimizeError(null);
    try {
      if (format === 'md') {
        downloadOptimizedMarkdown(optimizedText, id);
      } else {
        await downloadOptimizedPdf(optimizedText, id, 'Optimized Resume');
      }
    } catch (err) {
      console.error('optimized download failed', err);
      if (err instanceof ApiError) setOptimizeError(`${err.message} (${err.code})`);
      else setOptimizeError(err instanceof Error ? err.message : 'Download failed');
    } finally {
      setOptimizedDownloading(null);
    }
  }

  useEffect(() => {
    if (initial) return;
    let cancelled = false;
    (async () => {
      try {
        const r = await getReview(id);
        if (!cancelled) setReview(r);
      } catch (err) {
        if (cancelled) return;
        if (err instanceof ApiError) setError(`${err.message} (${err.code})`);
        else setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [id, initial]);

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-50 text-slate-600">
        Loading review...
      </div>
    );
  }

  if (error || !review) {
    return (
      <div className="mx-auto max-w-2xl px-6 py-16 text-center">
        <h1 className="mb-2 text-xl font-semibold">Review unavailable</h1>
        <p className="mb-6 text-sm text-slate-600">{error ?? 'Review not found or expired.'}</p>
        <Link to="/" className="text-blue-600 hover:underline">
          Start a new review
        </Link>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-5xl items-center justify-between px-6 py-4">
          <div>
            <h1 className="text-xl font-semibold">Review #{review.id.slice(0, 8)}</h1>
            <p className="text-sm text-slate-500">
              {review.role} &middot; {review.level} &middot;{' '}
              {new Date(review.createdAt).toLocaleString()}
            </p>
          </div>
          <div className="flex items-center gap-2">
            {downloadError && (
              <span className="text-xs text-red-600">{downloadError}</span>
            )}
            <button
              type="button"
              onClick={() => handleDownload('md')}
              disabled={downloading !== null}
              className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {downloading === 'md' ? 'Downloading...' : 'Download .md'}
            </button>
            <button
              type="button"
              onClick={() => handleDownload('pdf')}
              disabled={downloading !== null}
              className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {downloading === 'pdf' ? 'Downloading...' : 'Download .pdf'}
            </button>
            <button
              type="button"
              onClick={handleOptimize}
              disabled={optimizing}
              className="rounded-md bg-emerald-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {optimizing ? 'Generating...' : optimizedText ? 'Regenerate CV' : 'Generate Optimized CV'}
            </button>
            <Link
              to="/"
              className="rounded-md bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700"
            >
              New review
            </Link>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-5xl space-y-6 px-6 py-8">
        <Section title="Verdict">
          <div className="flex flex-col gap-6 md:flex-row md:items-center md:justify-between">
            <ScoreGauge score={review.overallScore} />
            <p className="max-w-md text-sm text-slate-700">{review.verdict}</p>
          </div>
        </Section>

        <Section title="Score breakdown">
          <BreakdownChart review={review} />
        </Section>

        <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
          <Section title="Strengths">
            <List items={review.strengths} tone="pos" />
          </Section>
          <Section title="Weaknesses">
            <List items={review.weaknesses} tone="neg" />
          </Section>
        </div>

        <Section title="Actionable feedback">
          <FeedbackList review={review} />
        </Section>

        <Section title="JD alignment">
          <JDPanel review={review} />
        </Section>

        <Section title="Deterministic signals">
          <Signals review={review} />
        </Section>

        {(optimizing || optimizedText || optimizeError) && (
          <Section id="optimized-cv" title="Optimized CV">
            {optimizeError && (
              <div className="mb-3 rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-800">
                {optimizeError}
              </div>
            )}
            {optimizing && !optimizedText && (
              <p className="text-sm text-slate-600">
                Generating an optimized rewrite. This typically takes 20-60 seconds...
              </p>
            )}
            {optimizedText && (
              <div className="space-y-4">
                <div className="flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    onClick={() => handleOptimizedDownload('md')}
                    disabled={optimizedDownloading !== null}
                    className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    {optimizedDownloading === 'md' ? 'Downloading...' : 'Download .md'}
                  </button>
                  <button
                    type="button"
                    onClick={() => handleOptimizedDownload('pdf')}
                    disabled={optimizedDownloading !== null}
                    className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    {optimizedDownloading === 'pdf' ? 'Downloading...' : 'Download .pdf'}
                  </button>
                  <span className="text-xs text-slate-500">
                    AI-generated rewrite. Review carefully; check any [bracketed] placeholders before use.
                  </span>
                </div>
                <pre className="max-h-[600px] overflow-auto whitespace-pre-wrap rounded-md border border-slate-200 bg-slate-50 p-4 font-mono text-xs leading-relaxed text-slate-900">
                  {optimizedText}
                </pre>
              </div>
            )}
          </Section>
        )}
      </main>
    </div>
  );
}
