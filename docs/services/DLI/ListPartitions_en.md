# ListPartitions

Obtaining the Partition List

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/partitions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListPartitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListPartitions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Request result. Value true indicates that the request is executed successfully. Value false indicates that the request fails to be executed.
  message
    string    Information
  partitions.partition_infos.[N].create_time
    integer    Created
  partitions.partition_infos.[N].last_access_time
    integer    Last update time.
  partitions.partition_infos.[N].last_ddl_time
    integer    Execution time of the last DDL statement. The timestamp is in seconds.
  partitions.partition_infos.[N].locations.[N]
    array<string>    Path. This parameter is displayed only for foreign tables.
  partitions.partition_infos.[N].num_files
    integer    Number of files in a partition.
  partitions.partition_infos.[N].num_rows
    integer    Total rows in the partition.
  partitions.partition_infos.[N].partition_name
    string    Partition name.
  partitions.partition_infos.[N].total_size
    integer    Total size of data in the partition, in bytes.
  partitions.total_count
    integer    Total number.
```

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
