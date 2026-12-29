CREATE FULLTEXT INDEX `adr_search` FOR (n:`ADR`) ON EACH [n.`title`, n.`context`, n.`decision`] OPTIONS {indexConfig: {`fulltext.analyzer`: 'standard-folding',`fulltext.eventually_consistent`: false}};
CREATE CONSTRAINT `adr_name` FOR (n:`ADR`) REQUIRE (n.`name`) IS UNIQUE;
