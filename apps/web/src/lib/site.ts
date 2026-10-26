// Public origin used for canonical URLs, sitemap and structured data.
export const siteUrl = process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000";

// Operator details for the legal pages. Set both before launch; unset values
// are left out of the pages instead of being invented.
export const legalEntity = process.env.NEXT_PUBLIC_LEGAL_ENTITY ?? "";
export const contactEmail = process.env.NEXT_PUBLIC_CONTACT_EMAIL ?? "";
