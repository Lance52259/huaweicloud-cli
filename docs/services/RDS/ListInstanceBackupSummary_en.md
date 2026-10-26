# ListInstanceBackupSummary

This API is used to list instance backup summaries.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/backups/summary`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us.
  --engine
    optional    string    query    **Description**：
    
    Engine type. Only RDS for MySQL, RDS for MariaDB, and TaurusDB standard edition are supported for filtering.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - mysql
    - mariadb
    - taurusdb
    
    **Default**：
    
    None.
  --instance_id
    optional    string    query    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    N/A.
    
    **Default**：
    
    None.
  --instance_name
    optional    string    query    **Description**：
    
    Instance name.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    N/A.
    
    **Default**：
    
    None.
  --limit
    optional    integer    query    **Description**：
    
    Number of records to query.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    The default value is 10. The value cannot be negative. The minimum value is 1, and the maximum value is 50.
    
    **Default**：
    
    10.
  --offset
    optional    integer    query    **Description**：
    
    Index position, offset. The query starts from the data after the specified offset.
    
    **Limitations**：
    
    Must be a number and cannot be negative.
    
    **Range**：
    
    An integer greater than or equal to 0.
    
    **Default**：
    
    0.
  --order_field
    optional    string    query    **Description**：
    
    Sort field.
    Sort query results by the specified field.
    
    **Limitations**：
    
    None.
    
    **Range**：
    - backup_used_space: Sort by total backup data size
    - obs: Sort by log backup usage
    
    **Default**：
    
    None.
  --order_rule
    optional    string    query    **Description**：
    
    Sort rule.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ASC: Sort in ascending order by the sort field
    - DESC: Sort in descending order by the sort field
    
    **Default**：
    
    DESC
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInstanceBackupSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstanceBackupSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "order_field": "value",
    "order_rule": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInstanceBackupSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "infos": [
    {
      "backup_used_space": 2308.01,
      "datastore": {
        "type": "mysql",
        "version": "8.0.41"
      },
      "instance_id": "3c96029500994cba823e3e9faa557c03in01",
      "name": "rds-test",
      "space": {
        "auditlog": 0,
        "cbr_snapshot": 0,
        "db": 100,
        "log": 200,
        "obs": 0.01,
        "obs_free": 100,
        "snapshot": 2308,
        "snapshot_free": 300
      }
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
