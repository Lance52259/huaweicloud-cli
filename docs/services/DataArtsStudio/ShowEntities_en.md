# ShowEntities

This API is used to query technical assets.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/entities/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --limit
    required    integer    body    Number of results displayed on each page. The default value is **10**.
  --query
    required    string    body    Keyword used for the query
  --type_names.[N]
    required    array<string>    body    Classification names, which can be obtained using List<String>
  --attributes
    optional    object    body    The key can be a table, and the value can be **rowCounts**, **tableSize**, **database**, **schema**, **namespace**, **ddlUpdateTime**, **dataUpdateTime**, or **ddlCreateTime**, or a combination of some of these values.
  --classifications.[N]
    optional    array<string>    body    Classifications, which can be obtained using List<String>
  --connection_names.[N]
    optional    array<string>    body    Connection names, which can be obtained using List<String>
  --description
    optional    string    body    Description
  --filter_criteria.name
    optional    string    body    Name. The value can only be **database**.
  --filter_criteria.operator
    optional    string    body    Operator
  --filter_criteria.value
    optional    string    body    Database name
  --is_import
    optional    boolean    body    Whether the asset is imported
  --offset
    optional    integer    body    Offset. The default value is **0**.
  --scroll_id
    optional    string    body    scroll_id
  --search_all_attributes
    optional    boolean    body    Whether to query assets by matching all attributes. Value **true** means to match all attributes, and value **false** means to match only the name and description.
  --security_levels.[N]
    optional    array<string>    body    Security levels, which can be obtained using List<String>
  --tags.[N]
    optional    array<string>    body    Tags, which can be obtained using List<String>
  --time_range.end
    optional    string    body    End time
  --time_range.start
    optional    string    body    Start time
  --time_range.time_type
    optional    string    body    Time type. The value can be **ddlUpdateTime**, **dataUpdateTime**, or **ddlCreateTime**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attributes": {},
    "classifications": [
      {}
    ],
    "connection_names": [
      {}
    ],
    "description": "string",
    "filter_criteria": {
      "name": "string",
      "operator": "string",
      "value": "string"
    },
    "is_import": true,
    "limit": 0,
    "offset": 0,
    "query": "string",
    "scroll_id": "string",
    "search_all_attributes": true,
    "security_levels": [
      {}
    ],
    "tags": [
      {}
    ],
    "time_range": {
      "end": "string",
      "start": "string",
      "time_type": "string"
    },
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
hcloud DataArtsStudio ShowEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of technical assets
  entities.[N].attributes
    object    Attributes
  entities.[N].connection.guid
    string    Associated GUID
  entities.[N].connection.display_text
    string    Displayed text
  entities.[N].connection.type_name
    string    Type name
  entities.[N].connection.connection_type
    string    Connection type
  entities.[N].connection.qualified_name
    string    Qualified name
  entities.[N].display_text
    string    Displayed text
  entities.[N].guid
    string    Asset GUID
  entities.[N].type_name
    string    Type name
  entities.[N].tags.[N].name
    string    Asset name
  entities.[N].tags.[N].dexcription
    object    Tag description
  entities.[N].tags.[N].display_text
    string    Tag name
  entities.[N].tags.[N].relation_guid
    string    Associated GUID
  entities.[N].tags.[N].tag_guid
    string    GUID associated with the tag
  entities.[N].classification_names.[N]
    array<string>    Classification names
  scroll_id
    string    scroll_id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "entities": [
    {
      "attributes": {
        "create_time": null,
        "description": "",
        "name": "cbu_training",
        "owner": "wangyongjie",
        "qualified_name": "cbu_training@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "security_level": null
      },
      "classification_names": [],
      "connection": {
        "connection_type": "dli",
        "display_text": "dli",
        "guid": "0fff4057-c206-4dc3-a4ac-73ffc332bc9a",
        "qualified_name": "dli@0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "type_name": "Connection"
      },
      "display_text": "cbu_training",
      "guid": "e2b12c35-48ee-441f-a357-e338a85f5d00",
      "tags": [],
      "type_name": "dli_database"
    }
  ],
  "scroll_id": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
