expect scopes '{}' '.scopes == {}'

"$bin/qlink" init
expect scopes '{}' '.scopes == {}'

cat > qlink.yaml <<'YAML'
scopes:
  api:
    description: HTTP API
    patterns:
      - apps/backend/api/**/*
  storage:
    description: Database access
YAML

expect scopes '{}' '.scopes.api == {"description":"HTTP API","patterns":["apps/backend/api/**/*"]}'
reject add '{"title":"Use JSON","status":"accepted","context":"Exchange","decision":"Encode","consequences":"Portable","scopes":["unknown"]}'

expect add '{"title":"Use JSON","status":"accepted","context":"Exchange","decision":"Encode","consequences":"Portable","scopes":["api","storage"],"tags":["format"]}' '.name == "use-json"'
expect add '{"title":"Use SQL","status":"accepted","context":"Query","decision":"Select","consequences":"Portable","scopes":["storage"]}' '.name == "use-sql"'

expect read '{"name":"use-json"}' '.content.scopes == ["api","storage"]'
expect list '{}' 'map(select(.name == "use-json").content.scopes) == [["api","storage"]]'
expect search '{"phrase":"title:sql^3 title:json","scopes":["api"],"limit":1}' 'map(.name) == ["use-json"]'
expect search '{"phrase":"use","scopes":["storage","api"],"tags":["format"]}' 'map(.name) == ["use-json"]'
reject search '{"phrase":"use","scopes":["unknown"]}'
