# ListRelations

Search for relationship information by relationship name (fuzzy query is supported), creator, start time, and end time.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/relation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --begin_time
    optional    string    query    Left boundary of time filtering. This parameter is used together with end_time. Only time range filtering is supported. Unilateral filtering is invalid. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --create_by
    optional    string    query    Query by creator.
  --end_time
    optional    string    query    Right boundary for time filtering. This parameter is used together with begin_time to support only time range filtering. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --limit
    optional    integer    query    Number of records to be queried on each page, that is, Y records to be queried. The default value is 50, and the value range is [1,100].
  --name
    optional    string    query    Fuzzy query by name or code.
  --offset
    optional    integer    query    Start coordinate of the query, that is, the number of skipped data records. The value can only be 0 or an integer multiple of limit. If the value does not meet the requirement, the value is rounded down. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListRelations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "create_by": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.total
    integer    Total number.
  data.value.records.[N].id
    string    ID, which is a string
  data.value.records.[N].source_table_id
    string    Source table ID, which is a string
  data.value.records.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].name
    string    Relationship name.
  data.value.records.[N].source_table_name
    string    Name of the source table.
  data.value.records.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].role
    string    Role.
  data.value.records.[N].tenant_id
    string    Tenant ID.
  data.value.records.[N].source_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.records.[N].target_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.records.[N].create_by
    string    Creator.
  data.value.records.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].mappings.[N].relation_id
    string    Relationship ID, which is a string
  data.value.records.[N].mappings.[N].source_field_id
    string    Source field ID, which is a string
  data.value.records.[N].mappings.[N].target_field_id
    string    Destination field ID, which is a string
  data.value.records.[N].mappings.[N].source_field_name
    string    Name of the source table.
  data.value.records.[N].mappings.[N].target_field_name
    string    Name of the destination table.
  data.value.records.[N].mappings.[N].create_by
    string    Creator.
  data.value.records.[N].mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].mappings.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "records": [
        {
          "create_by": "string",
          "create_time": "string",
          "id": "string",
          "mappings": [
            {
              "create_by": "string",
              "create_time": "string",
              "id": "string",
              "relation_id": "string",
              "source_field_id": "string",
              "source_field_name": "string",
              "target_field_id": "string",
              "target_field_name": "string",
              "update_by": "string",
              "update_time": "string"
            }
          ],
          "name": "string",
          "role": "string",
          "source_table_id": "string",
          "source_table_name": "string",
          "source_type": "ONE",
          "target_table_id": "string",
          "target_table_name": "string",
          "target_type": "ONE",
          "tenant_id": "string",
          "update_by": "string",
          "update_time": "string"
        }
      ],
      "total": 0
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
