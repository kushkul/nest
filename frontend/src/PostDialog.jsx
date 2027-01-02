import { useEffect, useRef, useState } from 'react';
import { threadStatuses } from './threadStatuses';

const attachmentLabels = {
  quote: 'Quoted post',
  link: 'External link',
  video: 'Open video',
  broadcast: 'Open broadcast or replay',
  article: 'Read X Article',
  photo_link: 'View attached photos on X',
};

function isBackdropEvent(event) {
  if (event.target !== event.currentTarget) return false;
  const { left, right, top, bottom } = event.currentTarget.getBoundingClientRect();
  return event.clientX < left || event.clientX >= right || event.clientY < top || event.clientY >= bottom;
}

function webURL(value) {
  try {
    const url = new URL(value);
    return url.protocol === 'http:' || url.protocol === 'https:' ? url : null;
  } catch {
    return null;
  }
}

function PostPhoto({ photo, url }) {
  const [failed, setFailed] = useState(false);
  if (failed) return <p className="post-photo-error">Photo {photo.position} could not be loaded.</p>;

  return (
    <a className="post-photo" href={url} target="_blank" rel="noreferrer">
      <img
        src={url}
        alt={photo.alt_text || `Photo ${photo.position} from this post`}
        loading="lazy"
        decoding="async"
        onError={() => setFailed(true)}
      />
    </a>
  );
}

function PostAttachment({ attachment }) {
  const url = webURL(attachment.url);
  if (attachment.kind === 'more_photos') {
    return (
      <p className="post-attachment-note">
        More photos are attached to this post. {url && <a href={url.href} target="_blank" rel="noreferrer">View on X</a>}
      </p>
    );
  }
  if (attachment.kind === 'photos_unavailable') {
    return <p className="post-attachment-note">Some attached photos could not be downloaded.</p>;
  }
  if (!url || !Object.hasOwn(attachmentLabels, attachment.kind)) return null;

  const isQuote = attachment.kind === 'quote';
  const destination = attachment.kind === 'link' ? `${url.host}${url.pathname}` : url.host;
  return (
    <div className="post-attachment">
      <a className="post-attachment-link" href={url.href} target="_blank" rel="noreferrer">
        <span>{attachment.kind === 'video' && attachment.text ? 'View video on X' : attachmentLabels[attachment.kind]}</span>
        <span className="post-attachment-destination">{destination}</span>
      </a>
      {attachment.text && (isQuote
        ? <blockquote className="post-text">{attachment.text}</blockquote>
        : <p>{attachment.text}</p>)}
    </div>
  );
}

function LegacyAttachments({ thread }) {
  const [, ...paragraphs] = (thread.summary || '').split('\n\n');
  const text = paragraphs.join('\n\n');
  const original = webURL(thread.url);
  if (!text) return null;

  return (
    <p className="post-text">
      {text.split(/(https?:\/\/[^\s<>]+)/g).map((part, index) =>
        index % 2 === 0 ? part : <a key={index} href={part} target="_blank" rel="noreferrer">{part}</a>
      )}
      {original && paragraphs.includes('More images are attached to this post.') && (
        <> <a href={original.href} target="_blank" rel="noreferrer">View all photos on X</a></>
      )}
    </p>
  );
}

function PostBody({ thread, apiURL }) {
  const photos = thread.images || [];
  const attachments = thread.attachments || [];
  return (
    <>
      {thread.content?.trim() && <p className="post-text">{thread.content}</p>}
      {photos.length > 0 && (
        <section className="post-photos" data-count={photos.length} aria-label="Post photos">
          {photos.map((photo) => (
            <PostPhoto
              key={photo.position}
              photo={photo}
              url={`${apiURL}/api/threads/${thread.id}/images/${photo.position}`}
            />
          ))}
        </section>
      )}
      {attachments.length > 0 ? (
        <section className="post-attachments" aria-label="Post attachments">
          {attachments.map((attachment) => (
            <PostAttachment key={`${attachment.kind}:${attachment.url || ''}:${attachment.text || ''}`} attachment={attachment} />
          ))}
        </section>
      ) : <LegacyAttachments thread={thread} />}
      {!thread.content?.trim() && !photos.length && !attachments.length && !thread.summary?.includes('\n\n') && (
        <p className="post-text">Original post text is unavailable.</p>
      )}
    </>
  );
}

const threadDate = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

function SavedThread({ thread, apiURL }) {
  return (
    <>
      {thread.thread_partial && <p className="post-attachment-note">Partial thread. Some posts may be missing.</p>}
      <ol className="saved-thread-posts" aria-label="Thread posts" role="list">
        {thread.posts.map((post, index) => {
          const root = index === 0;
          const attachments = root && thread.attachments?.length ? thread.attachments : post.attachments;
          const item = { id: thread.id, content: post.content, attachments, images: root ? thread.images : [] };
          return (
            <li key={post.id} aria-current={thread.posts.length > 1 && post.id === thread.selected_post ? 'true' : undefined}>
              <div className="saved-thread-meta">
                {post.published_at && <time dateTime={post.published_at}>{threadDate.format(new Date(post.published_at))}</time>}
                <a href={post.url} target="_blank" rel="noreferrer">Open on X</a>
              </div>
              <PostBody thread={item} apiURL={apiURL} />
            </li>
          );
        })}
      </ol>
    </>
  );
}

function PostStatus({ status, saving, onChange }) {
  const [error, setError] = useState('');
  const currentIndex = threadStatuses.findIndex((stage) => stage.status === status);
  if (currentIndex === -1) return null;
  const visibleStatuses = threadStatuses.slice(Math.max(0, currentIndex - 1), currentIndex + 2);

  async function moveTo(destination) {
    setError('');
    try {
      await onChange(destination);
    } catch (error) {
      setError(error.message);
    }
  }

  return (
    <div className="post-status">
      <div className="post-status-pills" role="group" aria-label="Item status" aria-busy={saving}>
        {visibleStatuses.map((stage) => {
          const isCurrent = stage.status === status;
          const canMove = !isCurrent && !saving;
          return (
            <button
              key={stage.status}
              className="post-status-pill"
              type="button"
              aria-current={isCurrent ? 'step' : undefined}
              aria-disabled={!canMove}
              tabIndex={isCurrent ? -1 : 0}
              onClick={() => { if (canMove) moveTo(stage.status); }}
            >
              {stage.label}
            </button>
          );
        })}
      </div>
      <span className="post-status-saving" role="status">{saving ? 'Saving…' : ''}</span>
      {error && <p className="post-status-error" role="alert">{error}</p>}
    </div>
  );
}

export default function PostDialog({ thread, apiURL, savingStatus, onStatusChange, onClose }) {
  const dialogRef = useRef(null);
  const pointerStartedOutside = useRef(false);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog.open) dialog.showModal();
  }, []);

  function closeDialog() {
    dialogRef.current.close();
    onClose();
  }

  return (
    <dialog
      className="post-dialog"
      ref={dialogRef}
      aria-labelledby="post-dialog-title"
      onCancel={(event) => {
        event.preventDefault();
        closeDialog();
      }}
      onPointerDown={(event) => {
        pointerStartedOutside.current = event.button === 0 && isBackdropEvent(event);
      }}
      onClick={(event) => {
        if (pointerStartedOutside.current && isBackdropEvent(event)) closeDialog();
        pointerStartedOutside.current = false;
      }}
    >
      <div className="post-dialog-header">
        <h2 id="post-dialog-title">{thread.title || 'Untitled item'}</h2>
        <button className="post-dialog-close" type="button" aria-label="Close post" onClick={closeDialog} autoFocus>
          <span aria-hidden="true">×</span>
        </button>
        <PostStatus
          status={thread.status}
          saving={savingStatus}
          onChange={(status) => onStatusChange(thread.id, status)}
        />
      </div>
      <div className="post-dialog-body">
        {thread.posts?.length
          ? <SavedThread thread={thread} apiURL={apiURL} />
          : <PostBody thread={thread} apiURL={apiURL} />}
      </div>
    </dialog>
  );
}
