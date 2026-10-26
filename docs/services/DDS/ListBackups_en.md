# ListBackups

This API is used to query backups based on specified conditions.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_description
    optional    string    query    **Definition**
    Backup description. Fuzzy match is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --backup_id
    optional    string    query    **Definition**
    Backup ID.
    **Constraints**
    If the backup ID belongs to an automated incremental backup, the instance ID must be specified.
    **Range**
    N/A
    **Default Value**
    N/A
  --backup_name
    optional    string    query    **Definition**
    Backup name. Fuzzy match is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --backup_status
    optional    string    query    **Definition**
    Backup status.
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - BUILDING
    - FAILED
    **Default Value**
    N/A
  --backup_type
    optional    string    query    **Definition**
    Backup type.
    **Constraints**
    When the value of this field is Incremental, the instance ID must be transferred.
    **Range**
    - Auto: automated full backup
    - Manual: manual full backup
    - Incremental: automated incremental backup
    - If this parameter is not transferred, all full backups, including automated and manual full backups, are queried by default.
    **Default Value**
    N/A
  --begin_time
    optional    string    query    **Definition**
    Start time of the query. The format is **yyyy-mm-dd hh:mm:ss**. The value is in UTC format.
    **Constraints**
    When **end_time** is not empty, **begin_time** is mandatory.
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    optional    string    query    **Definition**
    End time of the query. The format is yyyy-mm-dd hh:mm:ss. The value is in UTC format.
    **Constraints**
    When begin_time is not empty, end_time is mandatory.
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Instance ID, which can be obtained by calling the API described in "Querying Instances and Details". If you do not have an instance, call the API described in "Creating a DB Instance" to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_name
    optional    string    query    **Definition**
    Instance name. Fuzzy match is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum backups to be queried.
    **Constraints**
    N/A
    **Range**
    **1–100**
    **Default Value**
    **100** If this parameter is not transferred, the first 100 backups are queried by default.
  --mode
    optional    string    query    **Definition**
    Instance mode.
    **Constraints**
    N/A
    **Range**
    - Sharding
    - ReplicaSet
    - Single
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Index offset. The query starts from the next backup creation time indexed by this parameter in a specified project. If **offset** is set to N, the query starts from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    The value must be greater than or equal to **0**.
    **Default Value**
    **0**: The query starts from the latest backup created.
  --order_field
    optional    string    query    **Definition**
    Sorting field.
    **Constraints**
    When **order_rule** is not empty, **order_field** is mandatory.
    **Range**
    - **name**: backup name
    - **instanceName**: instance name
    - **type**: backup type
    - **datastoreType**: engine type
    - **beginTime**: start time
    - **status**: backup status
    **Default Value**
    If this parameter is not specified, backups are sorted in descending order based on the backup start time, that is, the value of **begin_time** in the response.
  --order_rule
    optional    string    query    **Definition**
    Sorting rule.
    **Constraints**
    When **order_field** is not empty, **order_rule** is mandatory.
    **Range**
    **asc**: ascending order
    **desc**: descending order
    **Default Value**
    If this parameter is not specified, backups are sorted in descending order based on the backup start time, that is, the value of **begin_time** in the response.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListBackups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_description": "value",
    "backup_id": "value",
    "backup_name": "value",
    "backup_status": "value",
    "backup_type": "value",
    "begin_time": "value",
    "end_time": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "order_field": "value",
    "order_rule": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].id
    string    **Definition**
    The backup ID.
    **Range**
    N/A
  backups.[N].name
    string    **Definition**
    The backup name.
    **Range**
    N/A
  backups.[N].instance_id
    string    **Definition**
    The ID of the DB instance from which the backup was created. You can obtain the ID by calling the API for querying DB instances. If you do not have an instance, you can call the API used for creating an instance.
    **Range**
    N/A
  backups.[N].instance_name
    string    **Definition**
    The name of the DB instance for which the backup is created.
    **Range**
    N/A
  backups.[N].datastore.type
    string    **Definition**
    The DB engine.
    **Range**
    DDS-Community
  backups.[N].datastore.version
    string    **Definition**
    The database version. Versions 5.0, 4.4, 4.2, 4.0, and 3.4 are supported.
    **Range**
    The value can be **5.0**, **4.4**, **4.2**, **4.0**, or **3.4**.
  backups.[N].type
    string    **Definition**
    The backup type.
    **Range**
    - **Auto**: automated full backup
    - **Manual**: manual full backup
    - **Incremental**: automated incremental backup
  backups.[N].begin_time
    string    **Definition**
    The backup start time. The format of the start time is **yyyy-mm-dd hh:mm:ss**. The value is in UTC format.
    **Range**
    N/A
  backups.[N].end_time
    string    **Definition**
    The backup end time. The format of the end time is **yyyy-mm-dd hh:mm:ss**. The value is in UTC format.
    **Range**
    N/A
  backups.[N].status
    string    **Definition**
    The backup status.
    **Range**
    - BUILDING: Backup in progress
    - COMPLETED: Backup completed
    - FAILED: Backup failed
    - DISABLED: Backup being deleted
  backups.[N].size
    integer    **Definition**
    The backup size in KB.
    **Range**
    N/A
  backups.[N].description
    string    **Definition**
    The backup description.
    **Range**
    N/A
  backups.[N].instance_status
    string    **Definition**
    Instance status.
    **Range**
    - **normal**: An instance is running normally.
    - **abnormal**: An instance is abnormal.
    - **creating**: An instance is being created.
    - **frozen**: An instance is frozen.
    - **data_disk_full**: The storage space is full.
    - **enlargefail**: Nodes failed to be added to the instance.
  backups.[N].instance_mode
    string    **Definition**
    Instance mode.
    **Range**
    - Sharding
    - ReplicaSet
    - Single
  backups.[N].is_instance_restoring
    boolean    **Definition**
    Whether the current instance is being restored or checked.
    **Range**
    - **true**: The instance is being restored or checked. The instance backup cannot be deleted.
    - **false**: The instance is not being restored or checked. The instance backup can be deleted.
  backups.[N].backup_method
    string    **Definition**
    Backup method.
    **Range**
    - **Snapshot**: snapshot backup
    - **Physical**: physical backup
    - **Logical**: logical backup
    - **Incremental**: incremental backup
  backups.[N].kms_enable
    boolean    **Definition**
    Whether KMS encryption is enabled.
    **Range**
    - **true**: KMS encryption is enabled.
    - **false**: KMS encryption is disabled.
  backups.[N].deletable
    boolean    **Definition**
    Whether the backup can be deleted. If a full backup policy is enabled, automated backups cannot be deleted. Manual backups can be deleted.
    **Range**
    - **true**: The backup can be deleted.
    - **false**: The backup cannot be deleted.
  total_count
    integer    **Definition**
    The total number of queried records.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "begin_time": "2018-08-06 12:41:14",
      "datastore": {
        "type": "DDS-Community",
        "version": 3.2
      },
      "description": "backup description",
      "end_time": "2018-08-06 12:43:14",
      "id ": "43e4feaab48f11e89039fa163ebaa7e4br02",
      "instance_id": "43e4feaab48f11e89039fa163ebaa7e4in02",
      "instance_name": "cluster-test",
      "name": "backup-test",
      "size": 2803,
      "status": "COMPLETED",
      "type": "auto"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
