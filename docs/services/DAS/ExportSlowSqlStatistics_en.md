# ExportSlowSqlStatistics

After this function is enabled, the slow SQL statistics list is exported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Database type. DDS-Community is supported.
  --end_at
    required    integer    body    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    body    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --limit
    optional    integer    body    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --node_ids.[N]
    optional    array<string>    body    Node ID list
  --offset
    optional    integer    body    Offset If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --statistics_field
    optional    string    body    Statistics Field. node_id, sql_type, db_name, collection, user, and client are supported. The default field is node_id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportSlowSqlStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportSlowSqlStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore_type": "DDS-Community",
    "end_at": 0,
    "limit": 0,
    "node_ids": [
      {}
    ],
    "offset": 0,
    "start_at": 0,
    "statistics_field": "node_id"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportSlowSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  statistics_list.[N].execute_count
    integer    Number of executions
  statistics_list.[N].avg_execute_time
    number    Average execution duration (s)
  statistics_list.[N].max_execute_time
    number    Max. execution duration (s)
  statistics_list.[N].avg_lock_wait_time
    number    Average lock wait time (s)
  statistics_list.[N].max_lock_wait_time
    number    Max. lock wait time (s)
  statistics_list.[N].avg_rows_sent
    number    Average number of documents returned
  statistics_list.[N].max_rows_sent
    number    Max. number of documents returned
  statistics_list.[N].avg_rows_examined
    number    Average documents scanned
  statistics_list.[N].max_rows_examined
    number    Max. number of documents scanned
  statistics_list.[N].avg_key_examined
    number    Average number of indices scanned
  statistics_list.[N].max_key_examined
    number    Max. number of indices scanned
  statistics_list.[N].node_id
    string    Node ID, assigned when statistics collected by node_id.
  statistics_list.[N].node_name
    string    Node name, assigned when statistics collected by node_name.
  statistics_list.[N].sql_type
    string    SQL statement type, assigned when statistics collected by sql_type.
  statistics_list.[N].db_name
    string    Database name, assigned when statistics collected by db_name or collection.
  statistics_list.[N].collection
    string    Database table, assigned when statistics collected by collection.
  statistics_list.[N].user
    string    User name, assigned when statistics collected by user.
  statistics_list.[N].client
    string    Client, assigned when statistics collected by client.
  total_count
    integer    Total slow SQL statistics
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics_list": [
    {
      "avg_execute_time": 5.000509315066868,
      "avg_key_examined": 0,
      "avg_lock_wait_time": 1,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "execute_count": 6,
      "max_execute_time": 5.008123874664307,
      "max_key_examined": 0,
      "max_lock_wait_time": 1,
      "max_rows_examined": 0,
      "max_rows_sent": 1,
      "node_id": "fec05693c76c4f389561051db430324cno02",
      "node_name": "dds-1234_node_1"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
