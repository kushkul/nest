import { useEffect, useRef } from 'react';

export default function PostDialog({ thread, onClose }) {
  const dialogRef = useRef(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog.open) dialog.showModal();
  }, []);

  return (
    <dialog className="post-dialog" ref={dialogRef} onClose={onClose} aria-labelledby="post-dialog-title">
      <div className="post-dialog-header">
        <h2 id="post-dialog-title">{thread.title || 'Untitled item'}</h2>
        <form method="dialog">
          <button className="tag-button" type="submit" autoFocus>Close</button>
        </form>
      </div>
      <div className="post-dialog-body">
        <p className="post-text">{thread.content?.trim() ? thread.content : 'Original post text is unavailable.'}</p>
      </div>
    </dialog>
  );
}
