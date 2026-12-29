expect list '{}' '. == []'
reject add '{"title":"Use Git","status":"cancelled","context":"Track revisions","decision":"Commit every ADR","consequences":"Retain history"}'
reject add '{"title":"Use Git","status":"accepted","context":"Track revisions","decision":"Commit every ADR","consequences":"   "}'
expect add '{"title":"Use Git","status":"accepted","context":"Track revisions","decision":"Commit every ADR","consequences":"Retain history","tags":["vcs","tools"]}' '.name == "use-git"'
expect add '{"title":"Publish ADRs","status":"proposed","context":"Share decisions","decision":"Publish from Git","consequences":"Readers need repository access","related":["use-git","unknown","use-git"]}' '.name == "publish-adrs"'

reject add '{"title":" use GIT ","status":"rejected","context":"Duplicate","decision":"Replace history","consequences":"Lose revisions"}'
reject read '{"name":"unknown"}'

expect read '{"name":"use-git"}' '
    .name == "use-git" and .content.title == "Use Git" and .content.context == "Track revisions" and
    .content.status == "accepted" and .content.consequences == "Retain history" and
    .content.tags == ["vcs","tools"] and .content.decision == "Commit every ADR" and .created_at > 0 and .modified_at >= .created_at'
expect read '{"name":"publish-adrs"}' '.related == [{"type":"RELATED_TO","target":"use-git"}]'

expect list '{}' '
    (map(.name) | sort) == ["publish-adrs","use-git"] and
    all(.modified_at > 0) and . == sort_by(-.modified_at, .name)'
expect list '{"limit":1}' 'length == 1 and .[0].name == "publish-adrs"'
expect list '{"limit":0}' '. == []'
