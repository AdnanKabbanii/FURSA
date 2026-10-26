# Evidence and permission record

**Default:** a draft observation is not verified or cleared for publication. Use explicit unknowns. The same observation can support one claim and be irrelevant to another.

~~~yaml
evidence_id: TO_ASSIGN
record_type: observation
is_demo: false
scope: private
workspace_id: TO_ASSIGN_IF_PRIVATE
project_id: TO_ASSIGN_IF_PRIVATE
provider_or_study: TO_RECORD
source_url_or_protected_reference: TO_RECORD
access_method: TO_RECORD
publication_or_observation_date: null
collected_at: null
country_code: null
country_basis: unknown
buyer_segment: null
original_language: null
dialect_label: unknown
independent_business_key: TO_ASSIGN_WITHOUT_PUBLIC_IDENTITY
duplicate_family_key: null
permitted_original_text: null
permitted_summary: null
translation: null
translation_method_and_reviewer: null
problem: null
reported_frequency: null
reported_cost_and_currency: null
current_workaround: null
payment_signal_type: unknown
sampling_limitations: null
source_permission_id: TO_ASSIGN
permission_status: reviewing
allowed_purposes: []
allowed_audiences: []
ai_processing_allowed: false
quotation_allowed: false
export_allowed: false
retention_expires_at: null
refresh_due_at: null
withdrawal_channel: TO_RECORD
claim_links: []
reviewer: null
reviewed_at: null
~~~

Use protected references for private consent and transaction records; never replace them with a public download URL. Unknown expiry requires a review decision, not indefinite retention by default.

## Claim linkage

| Claim ID | Relation: supports/contradicts/context only | Why this evidence is relevant | Scope/date limitations |
| --- | --- | --- | --- |
| TO_ASSIGN | context only until reviewed | TO_EXPLAIN | TO_RECORD |

## Provenance review

Who created the material? Who granted permission and for what? Does permission cover AI processing, shared display, quotations, translations, exports and retention? What provider terms apply? Can the person withdraw? Are source and claim geography aligned? Is this independent from existing observations?

Neither a user checkbox nor a public URL creates rights the user/provider does not hold. Collect the minimum necessary and escalate unclear permission for review. Never fabricate an underlying source to complete this template.
