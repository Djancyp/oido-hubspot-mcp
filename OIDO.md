# Oido HubSpot

Manage HubSpot CRM records — contacts, companies, deals, notes, tickets, tasks,
and custom objects — using a HubSpot Private App access token.

## Setup

1. In HubSpot: **Settings → Integrations → Private Apps → Create a private app**.
2. On the **Scopes** tab, grant the CRM scopes you need, e.g.
   `crm.objects.contacts.read/write`, `crm.objects.companies.read/write`,
   `crm.objects.deals.read/write`.
3. Create the app, copy the **access token** from the **Auth** tab.
4. Paste it into the extension setting **HUBSPOT_TOKEN**, Save.

## Tools

All tools take an `object_type` (e.g. `contacts`, `companies`, `deals`, `notes`,
`tickets`, `tasks`, or a custom object name), so one tool set covers every CRM
object.

- `hubspot_list` — list records (optional `properties`, `limit`).
- `hubspot_search` — full-text search records by `query`.
- `hubspot_get` — get one record by `id`.
- `hubspot_create` — create a record from `properties` (name/value pairs).
- `hubspot_update` — update a record's `properties` by `id`.
- `hubspot_delete` — archive a record by `id`.
- `hubspot_associate` — link two records (e.g. attach a note to a contact).

## Common properties

- Contacts: `email`, `firstname`, `lastname`, `phone`, `company`.
- Companies: `name`, `domain`, `industry`, `city`.
- Deals: `dealname`, `amount`, `dealstage`, `pipeline`, `closedate`.
- Notes: `hs_note_body` (the note text). HubSpot sets the timestamp.

## Logging a note on a contact

1. `hubspot_create` with `object_type=notes`, `properties={"hs_note_body":"Called, left voicemail"}`.
2. `hubspot_associate` with `from_type=notes`, `from_id=<note id>`,
   `to_type=contacts`, `to_id=<contact id>`.
