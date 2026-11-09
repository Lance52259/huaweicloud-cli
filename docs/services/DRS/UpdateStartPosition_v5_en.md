# UpdateStartPosition

This API is used to update the start point of an incremental task.
- This API is available only for incremental synchronization scenarios from MySQL to MySQL, from MySQL to GaussDB(DWS), from MySQL to GaussDB(for MySQL), from MySQL to Oracle, from MySQL to Kafka, from GaussDB(for MySQL) to GaussDB(for MySQL), from GaussDB(for MySQL) to MySQL, from GaussDB(for MySQL) to Oracle, from GaussDB(for MySQL) to Kafka, from MongoDB to Kafka, and from MongoDB to DDS.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/jobs/{{job_id}}/start-position`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --file_and_position
    required    string    body    - When MySQL serves as the source database, run **show master status** to obtain the start point of the source database and set **File** and **Position** as prompted. For example, mysql-bin.000277:805,
    in which the file name can contain only 1 to 60 characters and cannot contain the following special character <>&:"\'/\\\\, the file number can contain only 3 to 20 digits, the binlog event position can contain only 1 to 20 digits, and the total length cannot exceed 100 characters. The value is in the format of File_name.file_number:Event_position.
    - When MongoDB serves as the source database, the source database logs are obtained from within the time range of the oplog, starting with the current start position. To check whether the start position is within the oplog time range, run **db.getReplicationInfo()** for a non-cluster instance, and for a cluster instance, run **db.watch([], {startAtOperationTime: Timestamp(xx, xx)})**, where xx is the start position you specified. The value is in the format of timestamp:incre. The values of **timestamp** and **incre** are integers ranging from 1 to 2,147,483,647.
  --gtid_set
    optional    string    body    This parameter is mandatory for tasks whose source database is MySQL. Run **show master status** to obtain the start point of the source database and set **Executed_Gtid_Set** as prompted. (If the source database is MySQL 5.5, synchronization tasks are not supported.)
    - Chinese characters and the following special characters are not allowed: <>&"\'/\\\\ Enter a maximum of 2048 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateStartPosition/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateStartPosition/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_and_position": "mysql-bin.000277:805",
    "gtid_set": "string"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateStartPosition/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
