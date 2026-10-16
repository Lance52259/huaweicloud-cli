# ShowAllInstancesBackups

Query the backup list according to specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
