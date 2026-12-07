expect list '{}' '. == []'
expect add '{"title":"Use Git","context":"Track revisions","decision":"Commit every ADR","tags":["vcs","tools"]}' '.name == "use-git"'
expect add '{"title":"Publish ADRs","context":"Share decisions","decision":"Publish from Git","related":["use-git","unknown","use-git"]}' '.name == "publish-adrs"'

reject add '{"title":" use GIT ","context":"Duplicate","decision":"Replace history"}'
reject read '{"name":"unknown"}'

expect read '{"name":"use-git"}' '
    .name == "use-git" and .title == "Use Git" and .context == "Track revisions" and
    .tags == ["vcs","tools"] and .decision == "Commit every ADR" and .created_at > 0 and .modified_at >= .created_at'
expect read '{"name":"publish-adrs"}' '.related == [{"type":"RELATED_TO","target":"use-git"}]'

# Modification times have second precision; ties sort by name.
expect list '{}' '
    (map(.name) | sort) == ["publish-adrs","use-git"] and
    all(.modified_at > 0) and . == sort_by(-.modified_at, .name)'
expect list '{"limit":1}' 'length == 1 and .[0].name == "publish-adrs"'
expect list '{"limit":0}' '. == []'
