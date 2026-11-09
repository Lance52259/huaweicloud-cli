# ListBackups

Query the backup list according to specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v4/{{project_id}}/backups`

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
    optional    string    query    Parameter Description:
    Backup type, case-sensitive.
    Constraints:
    Not applicable.
    Value Range:
     - The value is "Auto," indicating automatic full backup.
     - The value is "Manual," indicating a manual full backup.
     - When no value is passed for this field, by default, all full backups (including database and table-level backups) are queried, including both automatic and manual full backups.
    Default Value:
    Not applicable.
  --begin_time
    optional    string    query    Parameter Description:
    Query the start time of the backup, which is in the string format of yyyy-mm-ddThh:mm:ssZ, where T indicates the beginning of a certain time, and Z represents the time zone offset.
    Constraints:
    - When "end_time" has a value, "begin_time" is required.
    Value Range:
    Not applicable.
    Default Value:
    Default is empty.
  --datastore_type
    optional    string    query    Parameter Description:
    Indicates the database type.
    Constraints:
    Not applicable.
    Value Range:
    Not applicable.
    Default Value:
     - cassandra
     - redis
     - mongodb
     - influxdb
  --end_time
    optional    string    query    Parameter Description:
    Query the start and end time of the backup, which is in the string format of yyyy-mm-ddThh:mm:ssZ, where T indicates the beginning of a certain time, and Z indicates the time zone offset.
    Constraints:
    - When "begin_time" has a value, "end_time" is required.
    Value Range:
    Not applicable.
    Default Value:
    Default is empty.
  --instance_id
    optional    string    query    Parameter Description:
    Instance ID, which can be obtained by calling the "Query Instance List" API. If no instance has been requested, you can create one by calling the "Create Instance" API.
    Constraints:
    Not applicable.
    Value Range:
    Not applicable.
    Default Value:
    Not applicable.
  --limit
    optional    integer    query    Parameter Description:
    Query the maximum number of backups.
    Constraints:
    Not applicable.
    Value Range:
    1~100。
    Default Value:
    If this parameter is not specified, the first 100 instance records are queried by default.
  --offset
    optional    integer    query    Parameter Description:
    Index position offset, indicating that the corresponding backup information is queried after offsetting offset records in chronological order starting from the latest backup creation time under the specified project ID.
    Constraints:
    The value is greater than or equal to 0.
    Value Range:
    The value is greater than or equal to 0.
    Default Value:
    If this parameter is not passed, the default query offset is 0, indicating that the query starts from the latest backup created at the corresponding time.
  --type
    optional    string    query    Parameter Description:
    Backup strategy type.
    Constraints:
    Not applicable.
    Value Range:
    - Instance indicates querying instance-level backups.
    - DatabaseTable indicates querying database table-level backups.
    Default Value:
     Instance。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListBackups --skeleton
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
hcloud GaussDBforNoSQL ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].begin_time
    string    Backup start time, in the string format of yyyy-mm-ddThh:mm:ssZ, where T indicates the beginning of a certain time, and Z represents the time zone offset.
  backups.[N].database_tables.[N].database_name
    string    Indicates the database name.
  backups.[N].database_tables.[N].table_names.[N]
    array<string>    List of table names.
    - When table_names is empty, it indicates a database-level query.
    - When table_names is not empty, it indicates a table-level query.
  backups.[N].datastore.type
    string    Indicates the database type.
  backups.[N].datastore.version
    string    Database version.
  backups.[N].description
    string    Backup description information.
  backups.[N].end_time
    string    Backup end time, in the string format of yyyy-mm-ddThh:mm:ssZ, where T indicates the start of a certain time, and Z indicates the time zone offset.
  backups.[N].id
    string    Backup ID.
  backups.[N].instance_id
    string    Specifies the ID of the instance to which the backup belongs.
  backups.[N].instance_name
    string    Name of the instance to which the backup belongs.
  backups.[N].name
    string    Backup name.
  backups.[N].size
    number    Backup size, unit: KB.
  backups.[N].status
    string    Backup status. The options are as follows:
    - BUILDING：Backing up.
    - COMPLETED：Backup completed.
    - FAILED：Backup failed.
  backups.[N].type
    string    - The value is "Auto," indicating automatic full backup.
    - The value is "Manual," indicating a manual full backup.
  total_count
    integer    Total number of backups.
```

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
