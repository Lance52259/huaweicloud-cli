# GetInstancesNoIndexTables

To query the diagnosis data of a table without an index

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/no-index-tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --newest
    required    boolean    query    Specifies whether the query should focus on retrieving the most recent or up-to-date special tables.
  --table_type
    required    string    query    Table type.
  --limit
    optional    string    query    Query the number of records.
  --offset
    optional    string    query    Index position, offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS GetInstancesNoIndexTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS GetInstancesNoIndexTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "newest": true,
    "offset": "value",
    "table_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS GetInstancesNoIndexTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  last_diagnose_timestamp
    Integer    Specifies time in timestamp format
  tables
    array    List of Special Tables.
  tables.db_name
    string    Specifies database name
  tables.schema_name
    string    Specifies schema name
  tables.table_name
    string    Specifies table name
  total_count
    Integer    Specifies count of tables
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "last_diagnose_timestamp": "string",
  "tables": [
    {
      "db_name": "string",
      "schema_name": "string",
      "table_name": "string"
    }
  ],
  "total_count": "string"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
