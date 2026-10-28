-- GDELT dropped on 2026-10-28. From the review machine its API answered 429 or an
-- empty {} to every request, so no real response was ever collected, and news
-- article counts were the weakest of the proposed signals. No connector exists.
update source_permissions set
  status = 'rejected', allowed_purposes = '{}', allowed_audiences = '{}',
  conditions = 'Dropped 2026-10-28: API rate-limited the review machine and never returned a usable response. Reconsider only from a server with a different IP, and verify the response shape first.',
  reviewer = 'founder decision 2026-10-28', updated_at = now()
where id = 'gdelt_doc';
