# Our own SQL generator instead of ent

The models get SQL code from our own generator, built on plain `database/sql`, rather than from [ent](https://entgo.io/), which was considered. ent would have given us migrations, a query client, and the three dialects for free. But it forces a Go field named `id` to be the primary key, which collides with the canonical `id` (the UUID or natural key). It can't create native PostgreSQL enum types without Atlas Pro. It generates its own entity types alongside the canonical models, and it would turn every struct table into an ent schema of its own. We chose exact control over the schema rules in [SQL generation](/docs/global-notes/sql.md), and native enums, over that free functionality.

## Consequences

- Migrations, the query layer, and support for each dialect are ours to build and maintain. For now, migrations are left out entirely (`CREATE TABLE IF NOT EXISTS` only).
