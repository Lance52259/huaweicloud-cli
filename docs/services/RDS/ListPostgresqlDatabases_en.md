# ListPostgresqlDatabases

This API is used to query details about databases of a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `GET 02 /v3/{{project_id}}/instances/{{instance_id}}/database/detail`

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
  --limit
    required    integer    query    Number of records on each page. The value range is from 1 (inclusive) to 100 (inclusive).
  --page
    required    integer    query    Page number. The value starts from **1**.
  --db
    optional    string    query    Database name; Ignoring case blur queries.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListPostgresqlDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPostgresqlDatabases --skeleton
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
    "db": "value",
    "limit": 1,
    "page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListPostgresqlDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "character_set": "utf8",
      "collate_set": "en_US.UTF-8",
      "comment": "comment",
      "name": "rds-test",
      "owner": "root",
      "size": 10777247
    },
    {
      "character_set": "utf8",
      "collate_set": "en_US.UTF-8",
      "comment": "comment",
      "name": "testdb1",
      "owner": "root",
      "size": 10777247
    },
    {
      "character_set": "utf8",
      "collate_set": "en_US.UTF-8",
      "comment": "comment",
      "name": "tt",
      "owner": "root",
      "size": 10777247
    }
  ],
  "total_count": 3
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
