export default function Loading() {
  return (
    <div role="status" aria-busy="true" className="loading-state">
      <p className="loading-en" lang="en">Loading research…</p>
      <p className="loading-ar" lang="ar">جارٍ تحميل البحث…</p>
      <div className="loading-title" aria-hidden="true" />
      <div className="loading-line" aria-hidden="true" />
      <div className="loading-panels" aria-hidden="true"><div /><div /></div>
    </div>
  );
}
