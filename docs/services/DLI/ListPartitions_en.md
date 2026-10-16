# ListPartitions

Obtaining the Partition List

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/partitions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Database name
  --table_name
    required    string    path    Table name.
  --limit
    optional    integer    query    Number of displayed partitions. The default value is 100.
  --offset
    optional    integer    query    Offset.
```

## Examples

1. Run `hcloud DLI ListPartitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListPartitions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value",
    "table_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DLI ListPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "list partitions succeed",
  "partitions": {
    "partition_infos": [
      {
        "create_time": 1579520179000,
        "last_access_time": 1579520179000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test"
      },
      {
        "create_time": 1579521406000,
        "last_access_time": 1579521406000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test1"
      },
      {
        "create_time": 1579521884000,
        "last_access_time": 1579521884000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test2"
      },
      {
        "create_time": 1579522085000,
        "last_access_time": 1579522085000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test3"
      }
    ],
    "total_count": 7
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0005",
  "error_msg": "Partition spec is invalid. The spec (NAME1) must be contained within the partition spec (name, age) defined in table '`jptest`.`p`';"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
