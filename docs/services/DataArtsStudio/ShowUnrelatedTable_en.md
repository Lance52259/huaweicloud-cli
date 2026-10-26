# ShowUnrelatedTable

search unrelated table

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/lineage/search/unrelated/table`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --attributes
    optional    object    body    attributes
  --classifications.[N]
    optional    array<string>    body    classifications
  --connection_names.[N]
    optional    array<string>    body    connection names
  --exclude_classifications
    optional    boolean    body    exclude classifications
  --exclude_security_levels
    optional    boolean    body    exclude security levels
  --exclude_tags
    optional    boolean    body    exclude tags
  --include_classification_attributes
    optional    boolean    body    include classification attributes
  --include_sub_classifications
    optional    boolean    body    include sub classifications
  --limit
    optional    integer    body    limit
  --offset
    optional    integer    body    offset
  --order
    optional    string    body    order
  --query
    optional    string    body    query
  --search_name_and_description
    optional    boolean    body    search name and description
  --security_levels.[N]
    optional    array<string>    body    security levels
  --term_names.[N]
    optional    array<string>    body    term names
  --type_names.[N]
    optional    array<string>    body    type names
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowUnrelatedTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowUnrelatedTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attributes": "value",
    "classifications": [
      {}
    ],
    "connection_names": [
      {}
    ],
    "exclude_classifications": true,
    "exclude_security_levels": true,
    "exclude_tags": true,
    "include_classification_attributes": true,
    "include_sub_classifications": true,
    "limit": 1,
    "offset": 1,
    "order": "value",
    "query": "value",
    "search_name_and_description": true,
    "security_levels": [
      {}
    ],
    "term_names": [
      {}
    ],
    "type_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowUnrelatedTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attributes.name.[N]
    array<string>    name
  attributes.values.[N]
    array<object>    values
  classification
    string    classification
  count
    integer    count
  entities.[N].type_name
    string    type name
  entities.[N].guid
    string    guid
  entities.[N].name
    string    name
  entities.[N].display_text
    string    display text
  entities.[N].status
    string    status. values：ACTIVE、DELETED
  entities.[N].classification_names.[N]
    array<string>    classification names
  entities.[N].classifications.[N].entity_guid
    string    guid
  entities.[N].classifications.[N].propagate
    boolean    is propagate
  entities.[N].classifications.[N].validity_periods.[N].start_time
    string    start time
  entities.[N].classifications.[N].validity_periods.[N].end_time
    string    end time
  entities.[N].classifications.[N].validity_periods.[N].time_zone
    string    time zone
  entities.[N].classifications.[N].type_name
    string    type name
  entities.[N].classifications.[N].attributes
    object    attributes of classification, structure: Map<String, Object>
  entities.[N].meaning_names.[N]
    array<string>    meaning names
  entities.[N].meanings.[N].confidence
    integer    confidence id
  entities.[N].meanings.[N].steward
    string    steward
  entities.[N].meanings.[N].source
    string    source
  entities.[N].meanings.[N].status
    string    status, enum:DISCOVERED,PROPOSED,IMPORTED,VALIDATED,DEPRECATED,OBSOLETE,OTHER
  entities.[N].meanings.[N].create_user
    string    create user
  entities.[N].meanings.[N].expression
    string    expression
  entities.[N].meanings.[N].display_text
    string    display info
  entities.[N].meanings.[N].term_guid
    string    term guid
  entities.[N].meanings.[N].relation_guid
    string    relation guid
  entities.[N].children
    object    map Map<String, AtlasEntityHeader>
  entities.[N].attributes
    object    map Map<String, Object>
  full_text_result.[N].entity.type_name
    string    type name
  full_text_result.[N].entity.guid
    string    guid
  full_text_result.[N].entity.name
    string    name
  full_text_result.[N].entity.display_text
    string    display text
  full_text_result.[N].entity.status
    string    status. values：ACTIVE、DELETED
  full_text_result.[N].entity.classification_names.[N]
    array<string>    classification names
  full_text_result.[N].entity.classifications.[N].entity_guid
    string    guid
  full_text_result.[N].entity.classifications.[N].propagate
    boolean    is propagate
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].start_time
    string    start time
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].end_time
    string    end time
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].time_zone
    string    time zone
  full_text_result.[N].entity.classifications.[N].type_name
    string    type name
  full_text_result.[N].entity.classifications.[N].attributes
    object    attributes of classification, structure: Map<String, Object>
  full_text_result.[N].entity.meaning_names.[N]
    array<string>    meaning names
  full_text_result.[N].entity.meanings.[N].confidence
    integer    confidence id
  full_text_result.[N].entity.meanings.[N].steward
    string    steward
  full_text_result.[N].entity.meanings.[N].source
    string    source
  full_text_result.[N].entity.meanings.[N].status
    string    status, enum:DISCOVERED,PROPOSED,IMPORTED,VALIDATED,DEPRECATED,OBSOLETE,OTHER
  full_text_result.[N].entity.meanings.[N].create_user
    string    create user
  full_text_result.[N].entity.meanings.[N].expression
    string    expression
  full_text_result.[N].entity.meanings.[N].display_text
    string    display info
  full_text_result.[N].entity.meanings.[N].term_guid
    string    term guid
  full_text_result.[N].entity.meanings.[N].relation_guid
    string    relation guid
  full_text_result.[N].entity.children
    object    map Map<String, AtlasEntityHeader>
  full_text_result.[N].entity.attributes
    object    map Map<String, Object>
  full_text_result.[N].score
    number    score
  query_text
    string    query text
  query_type
    string    query type. DSL,FULL_TEXT,GREMLIN,BASIC,ATTRIBUTE,RELATIONSHIP,ADVANCED
  referred_entities
    object    Map<String, AtlasEntityHeader>
  scroll_id
    string    scroll id
  search_parameters
    object    search parameters
  type
    string    type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attributes": null,
  "classification": null,
  "count": 78,
  "entities": [
    {
      "attributes": {
        "comments": null,
        "connectionQName": "hive@192.168.0.96-mrs_3x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
        "connectionType": "hive",
        "createTime": 1674961143000,
        "description": null,
        "name": "hive_02",
        "owner": "DA_test",
        "qualifiedName": "wk.hive_02@hive.192.168.0.96-mrs_3x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
        "securityLevel": null
      },
      "children": null,
      "classification_names": [],
      "classifications": null,
      "display_text": null,
      "guid": "9915ee1e-3803-4f4d-86b2-ee5dfadc0d46",
      "meaning_names": [],
      "meanings": [],
      "name": null,
      "status": "ACTIVE",
      "type_name": "hive_table"
    }
  ],
  "full_text_result": null,
  "query_text": "",
  "query_type": "ADVANCED",
  "referred_entities": null,
  "scroll_id": null,
  "search_parameters": null,
  "type": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
