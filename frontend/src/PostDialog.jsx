import { useEffect, useRef } from 'react';

function isBackdropEvent(event) {
  if (event.target !== event.currentTarget) return false;
  const { left, right, top, bottom } = event.currentTarget.getBoundingClientRect();
  return event.clientX < left || event.clientX >= right || event.clientY < top || event.clientY >= bottom;
}

export default function PostDialog({ thread, onClose }) {
  const dialogRef = useRef(null);
  const pointerStartedOutside = useRef(false);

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
        <p className="post-text">{thread.content?.trim() ? thread.content : 'Original post text is unavailable.'}</p>
      </div>
    </dialog>
  );
}
