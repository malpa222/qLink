expect add '{"title":"Use SQLite","context":"Single writer","decision":"Store data locally"}' '.name == "use-sqlite"'
expect add '{"title":"Use PostgreSQL","context":"Concurrent writers","decision":"Share a database"}' '.name == "use-postgresql"'
expect add '{"title":"Use managed PostgreSQL","context":"Reduce operations","decision":"Delegate backups"}' '.name == "use-managed-postgresql"'
expect add '{"title":"Pool connections","context":"Bound connections","decision":"Deploy PgBouncer"}' '.name == "pool-connections"'
expect add '{"title":"Add replicas","context":"Scale reads","decision":"Route reads to replicas"}' '.name == "add-replicas"'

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

expect read '{"name":"use-sqlite"}' '(.related // []) == []'
expect read '{"name":"use-postgresql"}' '.related == [{"type":"SUPERSEDES","target":"use-sqlite"}]'
expect read '{"name":"use-managed-postgresql"}' '.related == [{"type":"SUPERSEDES","target":"use-postgresql"}]'
expect read '{"name":"pool-connections"}' '.related == [{"type":"DEPENDS_ON","target":"use-managed-postgresql"}]'
expect read '{"name":"add-replicas"}' '(.related | sort_by(.type)) == [
    {"type":"CONFLICTS","target":"use-sqlite"},
    {"type":"EXTENDS","target":"use-managed-postgresql"},
    {"type":"RELATED_TO","target":"pool-connections"}
]'
