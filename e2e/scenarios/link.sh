expect add '{"title":"Use SQLite","status":"rejected","context":"Single writer","decision":"Store data locally","consequences":"Avoid a local database"}' '.name == "use-sqlite"'
expect add '{"title":"Use PostgreSQL","status":"accepted","context":"Concurrent writers","decision":"Share a database","consequences":"Operate a database server"}' '.name == "use-postgresql"'
expect add '{"title":"Use managed PostgreSQL","status":"accepted","context":"Reduce operations","decision":"Delegate backups","consequences":"Pay hosting fees"}' '.name == "use-managed-postgresql"'
expect add '{"title":"Pool connections","status":"proposed","context":"Bound connections","decision":"Deploy PgBouncer","consequences":"Maintain a proxy"}' '.name == "pool-connections"'
expect add '{"title":"Add replicas","status":"proposed","context":"Scale reads","decision":"Route reads to replicas","consequences":"Reads may be stale"}' '.name == "add-replicas"'

expect link '{"source":"use-postgresql","target":"use-sqlite","type":"SUPERSEDES"}' '.type == "SUPERSEDES" and .target == "use-sqlite"'
expect link '{"source":"use-managed-postgresql","target":"use-postgresql","type":"SUPERSEDES"}' '.type == "SUPERSEDES" and .target == "use-postgresql"'
expect link '{"source":"pool-connections","target":"use-managed-postgresql","type":"DEPENDS_ON"}' '.type == "DEPENDS_ON"'
expect link '{"source":"add-replicas","target":"use-managed-postgresql","type":"EXTENDS"}' '.type == "EXTENDS"'
expect link '{"source":"add-replicas","target":"use-sqlite","type":"CONFLICTS"}' '.type == "CONFLICTS"'
expect link '{"source":"add-replicas","target":"pool-connections","type":"RELATED_TO"}' '.type == "RELATED_TO"'
expect link '{"source":"add-replicas","target":"pool-connections","type":"references"}' '.type == "references"'
expect read '{"name":"add-replicas"}' '.related | any(.type == "references" and .target == "pool-connections")'
expect unlink '{"source":"add-replicas","target":"pool-connections","type":"references"}' '.type == "references" and .target == "pool-connections"'

reject link '{"source":"missing","target":"use-sqlite","type":"RELATED_TO"}'
reject link '{"source":"add-replicas","target":"missing","type":"RELATED_TO"}'

expect read '{"name":"use-sqlite"}' '.content.status == "rejected" and (.related // []) == []'
expect read '{"name":"use-postgresql"}' '.related == [{"type":"SUPERSEDES","target":"use-sqlite"}]'
expect read '{"name":"use-managed-postgresql"}' '.related == [{"type":"SUPERSEDES","target":"use-postgresql"}]'
expect read '{"name":"pool-connections"}' '.related == [{"type":"DEPENDS_ON","target":"use-managed-postgresql"}]'
expect read '{"name":"add-replicas"}' '(.related | sort_by(.type)) == [
    {"type":"CONFLICTS","target":"use-sqlite"},
    {"type":"EXTENDS","target":"use-managed-postgresql"},
    {"type":"RELATED_TO","target":"pool-connections"}
]'
