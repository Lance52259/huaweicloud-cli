# ShowInstanceBackups

This API is used to query the full backups of a specified instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --filter_content
    optional    string    query    **Definition**
    Filtering content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --filter_field
    optional    string    query    **Definition**
    Filter field type.
    **Constraints**
    N/A
    **Range**
    **name**: Filter backups by backup name.
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    100
  --offset
    optional    string    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
  --order_field
    optional    string    query    **Definition**
    
    Field based on which the query results are sorted.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **name**: backup name
    - **beginTime**: backup start time
    - **type**: backup type
    
    **Default Value**
    N/A
  --order_rule
    optional    string    query    **Definition**
    Sorting rule.
    
    **Constraints**
    N/A
    
    **Range**
    - **asc**: ascending order
    - **desc**: descending order
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowInstanceBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowInstanceBackups --skeleton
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
    "filter_content": "value",
    "filter_field": "value",
    "limit": "value",
    "offset": "value",
    "order_field": "value",
    "order_rule": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowInstanceBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].id
    string    **Definition**
    Backup ID.
    **Range**
    N/A
  backups.[N].description
    string    **Definition**
    Backup description.
    **Range**
    N/A
  backups.[N].instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  backups.[N].instance_name
    string    **Definition**
    Instance name.
    **Range**
    N/A
  backups.[N].name
    string    **Definition**
    Backup name.
    **Range**
    N/A
  backups.[N].size
    string    **Definition**
    Backup size.
    **Range**
    N/A
  backups.[N].size_unit
    string    **Definition**
    Unit of the size (KB).
    **Range**
    N/A
  backups.[N].status
    string    **Definition**
    Backup status.
    **Range**
    - **BUILDING**: The backup is in progress.
    - **COMPLETED**: The backup is completed.
    - **FAILED**: The backup failed.
    - **DELETING**: The backup is being deleted.
  backups.[N].created
    string    **Definition**
    Creation time.
    **Range**
    N/A
  backups.[N].updated
    string    **Definition**
    Update time.
    **Range**
    N/A
  backups.[N].backup_type
    string    **Definition**
    Backup type.
    **Range**
    - **Db**: physical backup
    - **Snapshot**: snapshot backup
  backups.[N].backup_level
    string    **Definition**
    Backup level.
    **Range**
    - **1**: level-1 backup
    - **2**: level-2 backup
  backups.[N].backup_method
    string    **Definition**
    Backup method.
    **Range**
    - **Db**: physical backup
    - **Snapshot**: snapshot backup
  backups.[N].use_detail
    string    **Definition**
    Usage details.
    **Range**
    N/A
  backups.[N].time_zone
    string    **Definition**
    UTC time zone.
    **Range**
    N/A
  backups.[N].backup_mode
    string    **Definition**：
    Backup Type。
    **Range**：
    - differential.
    - completed.
  total_count
    string    **Definition**
    Total number of backups.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "backup_level": "2",
      "backup_method": "Db",
      "backup_type": "Db",
      "created": "2026-01-04 17:30:30",
      "description": "Daily automated backup",
      "id": "backup-001",
      "instance_id": "instance-123",
      "instance_name": "prod-db",
      "name": "daily-backup-20231101",
      "size": "74464.0",
      "size_unit": "KB",
      "status": "COMPLETED",
      "time_zone": "UTC+08:00",
      "updated": "2026-01-04 17:34:24",
      "use_detail": "Production environment backup"
    }
  ],
  "total_count": "1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
