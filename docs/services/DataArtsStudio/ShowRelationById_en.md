# ShowRelationById

This API is used to obtain relationship details by ID.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/relation/{{id}}`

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
  --id
    required    string    path    Entity ID, which is a string
  --latest
    optional    boolean    query    Indicates whether to query the latest.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowRelationById --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowRelationById --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "latest": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowRelationById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    ID, which is a string
  data.value.source_table_id
    string    Source table ID, which is a string
  data.value.target_table_id
    string    Destination table ID, which is a string
  data.value.name
    string    Relationship name.
  data.value.source_table_name
    string    Name of the source table.
  data.value.target_table_name
    string    Name of the destination table.
  data.value.role
    string    Role.
  data.value.tenant_id
    string    Tenant ID.
  data.value.source_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.target_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.create_by
    string    Creator.
  data.value.update_by
    string    Person who updates the information.
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].id
    string    ID, which is a string
  data.value.mappings.[N].relation_id
    string    Relationship ID, which is a string
  data.value.mappings.[N].source_field_id
    string    Source field ID, which is a string
  data.value.mappings.[N].target_field_id
    string    Destination field ID, which is a string
  data.value.mappings.[N].source_field_name
    string    Name of the source table.
  data.value.mappings.[N].target_field_name
    string    Name of the destination table.
  data.value.mappings.[N].create_by
    string    Creator.
  data.value.mappings.[N].update_by
    string    Person who updates the information.
  data.value.mappings.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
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
