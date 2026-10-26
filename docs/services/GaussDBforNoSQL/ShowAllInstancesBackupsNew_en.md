# ShowAllInstancesBackupsNew

Query the backup list according to specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    optional    string    query    Backup ID.
  --backup_type
    optional    string    query    Backup type, case-sensitive.
    - The value is "Auto," indicating automatic full backup.
    - The value is "Manual," indicating a manual full backup.
    - When no value is passed for this field, by default, all full backups (including database and table-level backups) are queried, including both automatic and manual full backups.
  --begin_time
    optional    string    query    Query the start time of the backup, which is in the string format of yyyy-mm-ddThh:mm:ssZ. T indicates the beginning of a certain time, and Z represents the time zone offset. By default, it is left empty.
    - When "end_time" has a value, "begin_time" is required.
  --datastore_type
    optional    string    query    Indicates the database type.
    - cassandra
    - redis
    - mongodb
    - influxdb
  --end_time
    optional    string    query    Query the end time of the backup start, which is in the string format of yyyy-mm-ddThh:mm:ssZ. T indicates the beginning of a certain time, and Z represents the time zone offset. By default, it is left empty.
    - When "begin_time" has a value, "end_time" is required.
  --instance_id
    optional    string    query    Instance ID, which can be obtained by calling the "Query Instance List" API. If no instance has been requested, you can create one by calling the "Create Instance" API.
  --limit
    optional    integer    query    Query the maximum number of backups. Value range: 1–100. If this parameter is not specified, the first 100 instance records are queried by default.
  --offset
    optional    integer    query    Index position offset, which indicates that the corresponding backup information is queried after offsetting offset records in chronological order starting from the latest backup creation time under the specified project ID. The value must be greater than or equal to 0. If this parameter is not provided, the default offset is 0, indicating that the query starts from the latest backup creation time.
  --type
    optional    string    query    Backup strategy type. Possible values:
    - Instance indicates querying instance-level backups.
    - DatabaseTable indicates querying database table-level backups.
    - Default value: Instance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowAllInstancesBackupsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackupsNew --skeleton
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
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowAllInstancesBackupsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "begin_time": "2019-05-27T03:38:51+0000",
      "database_tables": [
        {
          "database_name": "DATABASE_X",
          "table_names": [
            "TABLE_A",
            "TABLE_B",
            "TABLE_C"
          ]
        },
        {
          "database_name": "DATABASE_Y",
          "table_names": null
        }
      ],
      "datastore": {
        "type": "cassandra",
        "version": "3.4"
      },
      "description": "backup description",
      "end_time": "2019-05-27T03:39:51+0000",
      "id": "43e4feaab48f11e89039fa163ebaa7e4br01",
      "instance_id": "43e4feaab48f11e89039fa163ebaa7e4br01",
      "instance_name": "cluster-test",
      "name": "backup-test",
      "size": 2803,
      "status": "COMPLETED",
      "type": "Auto"
    },
    {
      "begin_time": "2019-05-27T03:38:51+0000",
      "database_tables": [
        {
          "database_name": "DATABASE_X",
          "table_names": [
            "TABLE_A",
            "TABLE_B",
            "TABLE_C"
          ]
        },
        {
          "database_name": "DATABASE_Y",
          "table_names": null
        }
      ],
      "datastore": {
        "type": "cassandra",
        "version": "3.4"
      },
      "description": "backup description",
      "end_time": "2019-05-27T03:39:51+0000",
      "id": "43e4feaab48f11e89039fa163ebaa7e4br02",
      "instance_id": "43e4feaab48f11e89039fa163ebaa7e4br02",
      "instance_name": "cluster-test",
      "name": "backup-test-2",
      "size": 2803,
      "status": "COMPLETED",
      "type": "Manual"
    }
  ],
  "total_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
