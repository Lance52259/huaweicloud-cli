# ListDatabases

This API is used to query the information about all the databases.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyword
    optional    string    query    Keyword used to filter records.
  --limit
    optional    integer    query    Number of queried records.
  --offset
    optional    integer    query    Query offset.
  --tags
    optional    string    query    Filtering tags.
  --with-priv
    optional    boolean    query    Whether to return privacy information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListDatabases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "with-priv": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  database_count
    integer    Total number of databases.
  databases
    array    Response parameters for querying database information
  databases.database_name
    string    Database name.
  databases.description
    string    Description information about a database.
  databases.enterprise_project_id
    string    Enterprise project ID. The value **0** indicates the default enterprise project. For details about how to set enterprise projects, see the Enterprise Management User Guide.
    Notes:
    Users who have enabled Enterprise Management can set this parameter to bind a specified project.
  databases.owner
    string    Creator.
  databases.resource_id
    string    Resource ID
  databases.table_number
    integer    Number of tables in a database.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_count": 1,
  "databases": [
    {
      "database_name": "db1",
      "description": "this is for test",
      "enterprise_project_id": "string",
      "owner": "tenant1",
      "resource_id": "string",
      "table_number": 15
    }
  ],
  "is_success": true,
  "message": "message"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
