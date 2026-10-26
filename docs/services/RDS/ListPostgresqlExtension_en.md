# ListPostgresqlExtension

Obtains the extensions information of a specified database.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/extensions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --database_name
    required    string    query    Instance ID
  --limit
    optional    integer    query    Indicates the number of records to be queried. The default value is 100 and cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    integer    query    Index position, offset. The query starts from the offset of the first data record. The default value is 0. (The offset is 0 records, indicating that the query starts from the first record.) , must be a number and cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListPostgresqlExtension --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPostgresqlExtension --skeleton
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
    "database_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListPostgresqlExtension --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "extensions": [
    {
      "created": false,
      "database_name": "db1",
      "description": "pg_cron access method - signature file based index",
      "name": "pg_cron",
      "shared_preload_libraries": "pg_cron",
      "version": "1.0"
    },
    {
      "created": false,
      "database_name": "db1",
      "description": "connect to other PostgreSQL databases from within a database",
      "name": "dblink",
      "shared_preload_libraries": "",
      "version": "1.2"
    }
  ],
  "total_count": 2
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
