import { useEffect, useRef, useState } from 'react';

const attachmentLabels = {
  quote: 'Quoted post',
  link: 'External link',
  video: 'Open video',
  broadcast: 'Open broadcast or replay',
  article: 'Read X Article',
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

export default function PostDialog({ thread, apiURL, onClose }) {
  const dialogRef = useRef(null);
  const pointerStartedOutside = useRef(false);
  const photos = thread.images || [];
  const attachments = thread.attachments || [];

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog.open) dialog.showModal();
  }, []);

  return (
    <dialog
      className="post-dialog"
      ref={dialogRef}
      aria-labelledby="post-dialog-title"
      onClose={onClose}
      onPointerDown={(event) => {
        pointerStartedOutside.current = event.button === 0 && isBackdropEvent(event);
      }}
      onClick={(event) => {
        if (pointerStartedOutside.current && isBackdropEvent(event)) event.currentTarget.close();
        pointerStartedOutside.current = false;
      }}
    >
      <div className="post-dialog-header">
        <h2 id="post-dialog-title">{thread.title || 'Untitled item'}</h2>
        <button className="post-dialog-close" type="button" aria-label="Close post" onClick={() => dialogRef.current.close()} autoFocus>
          <span aria-hidden="true">×</span>
        </button>
      </div>
      <div className="post-dialog-body">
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
      </div>
    </dialog>
  );
}
