import type { Review } from '../types/review';

const BASE = '/api/v1';

export interface CreateReviewInput {
  file: File;
  role: string;
  level: string;
  jobDescription?: string;
}

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message);
  }
}

async function handle<T>(res: Response): Promise<T> {
  if (!res.ok) {
    let code = 'unknown';
    let msg = res.statusText;
    try {
      const body = await res.json();
      code = body.code ?? code;
      msg = body.error ?? msg;
    } catch {
      // ignore non-json error body
    }
    throw new ApiError(res.status, code, msg);
  }
  return res.json() as Promise<T>;
}

export async function createReview(input: CreateReviewInput): Promise<Review> {
  const fd = new FormData();
  fd.append('file', input.file);
  fd.append('role', input.role);
  fd.append('level', input.level);
  if (input.jobDescription) fd.append('jobDescription', input.jobDescription);
  const res = await fetch(`${BASE}/reviews`, { method: 'POST', body: fd });
  return handle<Review>(res);
}

export async function getReview(id: string): Promise<Review> {
  const res = await fetch(`${BASE}/reviews/${encodeURIComponent(id)}`);
  return handle<Review>(res);
}

export function reportUrl(id: string, format: 'md' | 'pdf'): string {
  return `${BASE}/reviews/${encodeURIComponent(id)}/report?format=${format}`;
}

export async function downloadReport(id: string, format: 'md' | 'pdf'): Promise<void> {
  const res = await fetch(reportUrl(id, format));
  if (!res.ok) {
    let code = 'download_failed';
    let msg = res.statusText;
    try {
      const body = await res.json();
      code = body.code ?? code;
      msg = body.error ?? msg;
    } catch {
      // non-json error body
    }
    throw new ApiError(res.status, code, msg);
  }
  const blob = await res.blob();
  triggerBlobDownload(blob, `review-${id.slice(0, 8)}.${format}`);
}

export async function optimizeCV(id: string): Promise<string> {
  const res = await fetch(`${BASE}/reviews/${encodeURIComponent(id)}/optimize`, {
    method: 'POST',
  });
  const body = await handle<{ text: string }>(res);
  return body.text;
}

export function downloadOptimizedMarkdown(content: string, id: string): void {
  const blob = new Blob([content], { type: 'text/markdown;charset=utf-8' });
  triggerBlobDownload(blob, `optimized-resume-${id.slice(0, 8)}.md`);
}

export async function downloadOptimizedPdf(content: string, id: string, title: string): Promise<void> {
  const res = await fetch(`${BASE}/render/text-pdf`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content, title }),
  });
  if (!res.ok) {
    let code = 'render_failed';
    let msg = res.statusText;
    try {
      const body = await res.json();
      code = body.code ?? code;
      msg = body.error ?? msg;
    } catch {
      // ignore
    }
    throw new ApiError(res.status, code, msg);
  }
  const blob = await res.blob();
  triggerBlobDownload(blob, `optimized-resume-${id.slice(0, 8)}.pdf`);
}

function triggerBlobDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
