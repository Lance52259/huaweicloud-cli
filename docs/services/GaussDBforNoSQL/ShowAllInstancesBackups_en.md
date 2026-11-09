# ShowAllInstancesBackups

Query the backup list according to specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of entries per page.
  --offset
    required    integer    query    Pagination and page numbers.
  --backup_id
    optional    string    query    Backup ID.
  --backup_type
    optional    string    query    Backup type.
  --begin_time
    optional    string    query    Query the start time of the backup, formatted as "yyyy-mm-dd hh:mm:ss." This time is in UTC.
  --datastore_type
    optional    string    query    If the engine type parameter is not provided, all engines will be queried.
  --end_time
    optional    string    query    Query the start and end time of the backup, formatted as "yyyy-mm-dd hh:mm:ss." This time is in UTC.
  --instance_id
    optional    string    query    Instance ID: If this parameter is not provided, the query will return all backup lists.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "datastore_type": "value",
    "end_time": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].begin_time
    string    Backup start time, formatted as "yyyy-mm-dd hh:mm:ss." This time is in UTC.
  backups.[N].datastore.type
    string    Indicates the database type.
  backups.[N].datastore.version
    string    Database version.
  backups.[N].description
    string    Backup description information.
  backups.[N].end_time
    string    Backup end time, in the format "yyyy-mm-dd hh:mm:ss." This time is in UTC.
  backups.[N].id
    string    Backup ID.
  backups.[N].instance_id
    string    Instance ID.
  backups.[N].instance_name
    string    Instance name.
  backups.[N].name
    string    Backup name.
  backups.[N].size
    number    Backup size, unit: KB.
  backups.[N].status
    string    Backup status.
  backups.[N].type
    string    Backup type.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "begin_time": "2022-01-01 00:00:00",
      "datastore": {
        "type": "redis",
        "version": "5.0.4.0"
      },
      "description": "Create backup test.",
      "end_time": "2022-01-01 01:00:00",
      "id": "042359855a184ce68cfe27deb5d5fdd8br12",
      "instance_id": "afab085da48748138eaaec11ed09fd30in12",
      "instance_name": "redis-ff23",
      "name": "backup-f698",
      "size": 1160.60254,
      "status": "COMPLETED",
      "type": "Manual"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
