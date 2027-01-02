import { useEffect, useRef, useState } from 'react';
import PostDialog from './PostDialog';
import redditIcon from './assets/reddit.svg';
import xIcon from './assets/x.svg';
import { threadStatuses } from './threadStatuses';

const avatarColors = ['lavender', 'peach', 'rose', 'mint'];
const apiURL = (import.meta.env.VITE_API_URL || 'http://localhost:8080').replace(/\/+$/, '');
const dateFormat = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' });
const countFormat = new Intl.NumberFormat(undefined, { notation: 'compact' });
const threadMetrics = [
  {
    name: 'Likes', field: 'likes_count', sourceField: 'like_count',
    path: 'M8 13.5 2.7 8.4a3.3 3.3 0 0 1 4.7-4.7l.6.6.6-.6a3.3 3.3 0 0 1 4.7 4.7Z',
  },
  {
    name: 'Replies', field: 'comments_count', sourceField: 'reply_count',
    path: 'M13.8 7.4a5.8 5.8 0 0 1-5.8 5.8 6.5 6.5 0 0 1-2-.3L2.5 14l1.1-3a5.8 5.8 0 1 1 10.2-3.6Z',
  },
  {
    name: 'Views', field: 'views_count', sourceField: 'impression_count',
    path: 'M2 8s2-4.6 6-4.6S14 8 14 8s-2 4.6-6 4.6S2 8 2 8Zm8 0a2 2 0 1 0-4 0 2 2 0 0 0 4 0Z',
  },
];
const platformIcons = new Map([
  ['x', { src: xIcon, name: 'X' }],
  ['reddit', { src: redditIcon, name: 'Reddit' }],
]);

function getSourceURL(url) {
  try {
    const source = new URL(url);
    if (source.protocol === 'https:' || source.protocol === 'http:') return source;
  } catch {
    return;
  }
}

function getPlatformIcon(platform, source) {
  if (platform) return platformIcons.get(platform.toLowerCase());
  const hostname = source?.hostname || '';
  if (/(^|\.)reddit\.com$/.test(hostname) || hostname === 'redd.it') return platformIcons.get('reddit');
  if (/(^|\.)(x|twitter)\.com$/.test(hostname)) return platformIcons.get('x');
}

async function apiRequest(path, { method = 'GET', body, signal } = {}) {
  const response = await fetch(`${apiURL}/api${path}`, {
    method,
    signal,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  if (response.status === 204) return;
  const data = await response.json().catch(() => null);
  if (!response.ok || data === null) {
    throw new Error(data?.error || 'The server could not complete the request.');
  }
  return data;
}

function threadRequest(path = '', options) {
  return apiRequest(`/threads${path}`, options);
}

function ThreadActions({ thread, onDelete }) {
  const [open, setOpen] = useState(false);
  const actionsRef = useRef(null);
  const triggerRef = useRef(null);

  useEffect(() => {
    if (!open) return;
    function closeOnOutsidePress(event) {
      if (!actionsRef.current?.contains(event.target)) setOpen(false);
    }
    document.addEventListener('pointerdown', closeOnOutsidePress);
    return () => document.removeEventListener('pointerdown', closeOnOutsidePress);
  }, [open]);

  function deleteItem() {
    const card = actionsRef.current.closest('.thread-card');
    const focusTarget = card.nextElementSibling?.querySelector('.more-btn')
      || card.previousElementSibling?.querySelector('.more-btn')
      || card.closest('.thread-list');
    focusTarget?.focus({ preventScroll: true });
    onDelete(thread.id);
  }

  return (
    <div
      className="thread-actions"
      ref={actionsRef}
      onBlur={(event) => {
        if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) setOpen(false);
      }}
      onKeyDown={(event) => {
        if (open && event.key === 'Escape') {
          setOpen(false);
          triggerRef.current.focus();
        }
      }}
    >
      <button
        className="more-btn"
        type="button"
        aria-label={`More options for ${thread.title || 'Untitled item'}`}
        aria-expanded={open}
        aria-controls={`thread-actions-${thread.id}`}
        ref={triggerRef}
        onClick={() => setOpen(!open)}
      >
        ⋮
      </button>
      <div className="thread-actions-panel" id={`thread-actions-${thread.id}`} hidden={!open}>
        <button type="button" className="thread-delete-btn" onClick={deleteItem}>Delete</button>
      </div>
    </div>
  );
}

function ThreadTags({ thread, onUpdate }) {
  const [draft, setDraft] = useState(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  async function saveTags(event) {
    event.preventDefault();
    setSaving(true);
    setError('');
    try {
      const updated = await threadRequest(`/${thread.id}/tags`, {
        method: 'PUT',
        body: { tags: draft.split(/\r?\n/) },
      });
      onUpdate(updated);
      setDraft(null);
    } catch (error) {
      setError(error.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="thread-tags">
      <div className="tag-row">
        {thread.tags.map((tag) => (
          <span key={tag} className="item-tag" data-tag={tag.toLowerCase()}>
            {tag}
          </span>
        ))}
        {draft === null && (
          <button
            type="button"
            className="tag-button"
            onClick={() => setDraft(thread.tags.join('\n'))}
          >
            {thread.tags.length ? 'Edit tags' : 'Add tags'}
          </button>
        )}
      </div>
      {draft !== null && (
        <form className="tag-editor" onSubmit={saveTags}>
          <label htmlFor={`tags-${thread.id}`}>Tags (one per line)</label>
          <textarea
            id={`tags-${thread.id}`}
            rows={3}
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            disabled={saving}
          />
          <div className="tag-editor-actions">
            <button type="submit" className="tag-button" disabled={saving}>
              {saving ? 'Saving…' : 'Save tags'}
            </button>
            <button
              type="button"
              className="tag-button"
              onClick={() => {
                setDraft(null);
                setError('');
              }}
              disabled={saving}
            >
              Cancel
            </button>
          </div>
          {error && <p role="alert">{error}</p>}
        </form>
      )}
    </div>
  );
}

function App() {
  const [threads, setThreads] = useState([]);
  const [activeStatus, setActiveStatus] = useState(threadStatuses[0].status);
  const [openThreadID, setOpenThreadID] = useState(null);
  const [savingStatuses, setSavingStatuses] = useState(() => new Set());
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState('');
  const [url, setURL] = useState('');
  const [includeThread, setIncludeThread] = useState(false);
  const [importTags, setImportTags] = useState('');
  const [autoTagging, setAutoTagging] = useState(null);
  const [fetching, setFetching] = useState(false);
  const [fetchError, setFetchError] = useState('');
  const [fetchMessage, setFetchMessage] = useState('');
  const [deleting, setDeleting] = useState(() => new Set());
  const [deleteError, setDeleteError] = useState(null);
  const deleteErrorTimer = useRef(null);
  const deletedDuringFetch = useRef(null);
  const activeTabRef = useRef(null);
  const visibleThreads = threads.filter((thread) => !deleting.has(thread.id));
  const activeThreads = visibleThreads.filter((thread) => thread.status === activeStatus);
  const openThread = visibleThreads.find((thread) => thread.id === openThreadID);

  useEffect(() => () => window.clearTimeout(deleteErrorTimer.current), []);

  useEffect(() => {
    const controller = new AbortController();
    async function loadThreads() {
      try {
        const saved = await threadRequest('', { signal: controller.signal });
        if (!controller.signal.aborted) setThreads(saved);
      } catch (error) {
        if (!controller.signal.aborted) setLoadError(error.message);
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    loadThreads();

    apiRequest('/features', { signal: controller.signal })
      .then((features) => {
        if (!controller.signal.aborted) setAutoTagging(features.external_post_tagging === true);
      })
      .catch(() => {
        if (!controller.signal.aborted) setAutoTagging(false);
      });

    return () => controller.abort();
  }, []);

  async function fetchThread(event) {
    event.preventDefault();
    if (loading || (!includeThread && autoTagging === null) || fetching || deleting.size || !url.trim()) return;

    const deleted = new Set();
    deletedDuringFetch.current = deleted;
    setFetching(true);
    setFetchError('');
    setFetchMessage('');
    try {
      const body = includeThread ? { url, include_thread: true } : { url };
      if ((includeThread || !autoTagging) && importTags.trim()) body.tags = importTags.split(/\r?\n/);
      const { thread, message } = await threadRequest('/fetch', { method: 'POST', body });
      if (deleted.has(thread.id)) return;
      setThreads((current) => {
        if (current.some((item) => item.id === thread.id)) {
          return current.map((item) => item.id === thread.id ? { ...thread, status: item.status } : item);
        }
        return [thread, ...current];
      });
      setURL('');
      setImportTags('');
      setFetchMessage(message);
    } catch (error) {
      setFetchError(error.message);
    } finally {
      deletedDuringFetch.current = null;
      setFetching(false);
    }
  }

  function updateThreadTags({ id, tags }) {
    setThreads((current) => current.map((thread) => thread.id === id ? { ...thread, tags } : thread));
  }

  async function updateThreadStatus(id, status) {
    setSavingStatuses((current) => new Set(current).add(id));
    try {
      const saved = await threadRequest(`/${id}/status`, { method: 'PUT', body: { status } });
      setThreads((current) => current.map((thread) => thread.id === id ? { ...thread, status: saved.status } : thread));
    } finally {
      setSavingStatuses((current) => {
        const remaining = new Set(current);
        remaining.delete(id);
        return remaining;
      });
    }
  }

  async function deleteThread(id) {
    setDeleting((current) => new Set(current).add(id));
    setOpenThreadID((current) => current === id ? null : current);
    try {
      await threadRequest(`/${id}`, { method: 'DELETE' });
      deletedDuringFetch.current?.add(id);
      setThreads((current) => current.filter((thread) => thread.id !== id));
    } catch {
      setDeleteError((current) => (current ?? 0) + 1);
      window.clearTimeout(deleteErrorTimer.current);
      deleteErrorTimer.current = window.setTimeout(() => setDeleteError(null), 3000);
    } finally {
      setDeleting((current) => {
        const remaining = new Set(current);
        remaining.delete(id);
        return remaining;
      });
    }
  }

  return (
    <div className="page-shell">
      <div className="dashboard">
        <header className="topbar">
          <form className="fetch-form" onSubmit={fetchThread}>
            <div className="fetch-row">
              <div className="input-wrap">
                <input
                  type="url"
                  placeholder="Paste an X post URL"
                  aria-label="X post URL"
                  value={url}
                  onChange={(event) => setURL(event.target.value)}
                  disabled={fetching}
                  required
                />
                <button
                  className="fetch-thread-toggle"
                  type="button"
                  role="switch"
                  aria-checked={includeThread}
                  onClick={() => setIncludeThread(!includeThread)}
                  disabled={fetching}
                >
                  <span className="fetch-thread-track" aria-hidden="true" />
                  Thread
                </button>
              </div>
              <button className="primary-btn" disabled={loading || (!includeThread && autoTagging === null) || fetching || deleting.size > 0}>
                <span>{fetching ? 'Fetching…' : 'Fetch'}</span>
              </button>
            </div>
            {(includeThread || autoTagging === false) && (
              <details className="import-tags">
                <summary>Tags (optional)</summary>
                <div className="tag-editor">
                  <label htmlFor="import-tags">One tag per line</label>
                  <textarea id="import-tags" rows={3} value={importTags} onChange={(event) => setImportTags(event.target.value)} disabled={fetching} />
                </div>
              </details>
            )}
          </form>
        </header>
        {fetchError && <p className="thread-list-message" role="alert">{fetchError}</p>}
        <div role="status">
          {fetchMessage && <p className="thread-list-message">{fetchMessage}</p>}
        </div>

        <div className="tabs-row" role="group" aria-label="Filter saved threads by status">
          {threadStatuses.map(({ label, status }) => (
            <button
              key={status}
              className={`tab ${activeStatus === status ? 'active' : ''}`}
              type="button"
              aria-pressed={activeStatus === status}
              aria-controls="saved-threads"
              ref={activeStatus === status ? activeTabRef : null}
              onClick={() => setActiveStatus(status)}
            >
              {label} <span>{visibleThreads.filter((thread) => thread.status === status).length}</span>
            </button>
          ))}
        </div>

        <div className="toolbar">
          <input
            type="text"
            className="search-box"
            placeholder="Search saved threads"
            aria-label="Search saved threads"
          />

          <button className="sort-btn" type="button">
            Sort: newest
          </button>
        </div>

        <main id="saved-threads" className="thread-list" aria-label="Saved threads" tabIndex={-1}>
          {loading && <p className="thread-list-message" role="status">Loading saved threads…</p>}
          {loadError && <p className="thread-list-message" role="alert">{loadError}</p>}
          {!loading && !loadError && activeThreads.length === 0 && (
            <p className="thread-list-message">
              {visibleThreads.length === 0 ? 'No saved threads yet.' : 'No saved threads in this status.'}
            </p>
          )}
          {activeThreads.map((thread) => {
            const source = getSourceURL(thread.url);
            const icon = getPlatformIcon(thread.platform, source);
            const displayDate = thread.published_at || thread.created_at;
            const author = thread.author_name || thread.author_handle;
            return (
              <article key={thread.id} className="thread-card">
                <div className={`avatar ${avatarColors[(thread.id - 1) % avatarColors.length]}`} aria-hidden="true">
                  {author?.replace(/^@/, '').trim().split(/\s+/).slice(0, 2).map((word) => word[0]).join('') || '?'}
                </div>

                <div className="thread-content">
                  <div className="thread-header-row">
                    <div className="author-block">
                      <span className="author-name">{author || 'Unknown author'}</span>
                      {thread.author_name && thread.author_handle && <span className="handle">{thread.author_handle}</span>}
                      <span className="date-source">
                        <span aria-hidden="true">·</span>
                        <time className="time" dateTime={displayDate}>
                          {dateFormat.format(new Date(displayDate))}
                        </time>
                        {icon && (
                          <>
                            <span aria-hidden="true">·</span>
                            {source ? (
                              <a className="source-link" href={source.href} target="_blank" rel="noopener noreferrer" aria-label={`Open original post on ${icon.name}`}>
                                <img className="source-icon" src={icon.src} alt="" width="12" height="12" />
                              </a>
                            ) : (
                              <img className="source-icon" src={icon.src} alt={icon.name} width="12" height="12" />
                            )}
                          </>
                        )}
                      </span>
                    </div>

                    <ThreadActions thread={thread} onDelete={deleteThread} />
                  </div>

                  <div className="thread-preview">
                    <h3>
                      <button
                        className="thread-open"
                        type="button"
                        aria-haspopup="dialog"
                        onClick={(event) => {
                          event.currentTarget.focus({ preventScroll: true });
                          setOpenThreadID(thread.id);
                        }}
                      >
                        {thread.title || 'Untitled item'}
                      </button>
                    </h3>
                    {thread.summary && <p className="thread-summary">{thread.summary}</p>}
                  </div>

                  <div className="thread-meta">
                    {threadMetrics.map(({ name, path, field, sourceField }) => {
                      const count = thread.public_metrics ? thread.public_metrics[sourceField] : thread[field];
                      if (count == null) return null;
                      return (
                        <span key={field} className="meta-metric" title={name}>
                          <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.25" strokeLinejoin="round" aria-hidden="true">
                            <path d={path} />
                          </svg>
                          <span className="metric-name">{name}{' '}</span>
                          <span className="metric-count">{countFormat.format(count)}</span>
                        </span>
                      );
                    })}
                  </div>

                  <div className="thread-footer">
                    <ThreadTags thread={thread} onUpdate={updateThreadTags} />
                    <button className="save-indicator" type="button">
                      {thread.saved ? 'Saved' : 'Save'}
                    </button>
                  </div>
                </div>
              </article>
            );
          })}
        </main>
        {openThread && (
          <PostDialog
            thread={openThread}
            apiURL={apiURL}
            savingStatus={savingStatuses.has(openThread.id)}
            onStatusChange={updateThreadStatus}
            onClose={() => {
              setOpenThreadID(null);
              if (openThread.status !== activeStatus) activeTabRef.current?.focus({ preventScroll: true });
            }}
          />
        )}
      </div>
      <div role="alert" className="delete-notification">
        {deleteError !== null && <p key={deleteError}>Couldn’t delete this item. Try again.</p>}
      </div>
    </div>
  );
}

export default App;
