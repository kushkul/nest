import threads from '../../sample_data/threads.json';

const tabs = [
  { label: 'Yet to visit', count: 150 },
  { label: 'Working', count: 3 },
  { label: 'Done', count: 38 },
];

const filters = ['Engineering', 'Writing', 'Career', 'Personal'];

function App() {
  return (
    <div className="page-shell">
      <div className="dashboard">
        <header className="topbar">
          <div className="input-wrap">
            <input
              type="text"
              placeholder="Paste a tweet or thread URL"
              aria-label="Thread URL"
            />
          </div>

          <button className="primary-btn">Fetch thread</button>
        </header>

        <div className="tabs-row" aria-label="Thread status tabs">
          {tabs.map(({ label, count }, index) => (
            <button
              key={label}
              className={`tab ${index === 0 ? 'active' : ''}`}
              type="button"
            >
              {label} <span>{count}</span>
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

        <div className="chip-row">
          {filters.map((filter) => (
            <button key={filter} className="chip" type="button">
              {filter}
            </button>
          ))}
        </div>

        <main className="thread-list">
          {threads.map((thread) => (
            <article key={thread.id} className="thread-card">
              <div className={`avatar ${thread.accent}`}>
                {thread.initials}
              </div>

              <div className="thread-content">
                <div className="thread-header-row">
                  <div className="author-block">
                    <span className="author-name">{thread.author}</span>
                    <span className="handle">{thread.handle}</span>
                    <span className="time">· {thread.time}</span>
                  </div>

                  <button className="more-btn" type="button" aria-label="More options">
                    ⋮
                  </button>
                </div>

                <h3>{thread.title}</h3>

                {thread.summary && <p>{thread.summary}</p>}

                <div className="thread-meta">
                  <span className="meta-metric">♡ {thread.likes}</span>
                  <span className="meta-metric">💬 {thread.comments}</span>
                  <span className="meta-metric">👁 {thread.views}</span>
                </div>

                <div className="thread-footer">
                  <div className="category-wrap">
                    <span className={`tag tag-${thread.category}`}>{thread.category}</span>
                    <span className="meta-type">{thread.threadType}</span>
                  </div>

                  <button className="save-indicator" type="button">
                    {thread.saved ? 'Saved' : 'Save'}
                  </button>
                </div>
              </div>
            </article>
          ))}
        </main>

        <div className="load-more-wrap">
          <button className="load-more" type="button">
            Showing 4 of 150 · Load more
          </button>
        </div>
      </div>
    </div>
  );
}

export default App;
