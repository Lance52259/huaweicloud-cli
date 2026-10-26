# ShowRestoreAvailableTables

This API is used to query available tables for table-level PITR.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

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
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --last_table_info
    required    string    query    **Definition**
    
    Whether the data is restored to the most recent table.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: most recent table
    - **false**: time-specific table
    
    **Default Value**
    
    N/A
  --restore_time
    required    string    query    **Definition**
    
    Backup time point.
    
    **Constraints**
    
    The value is a Unix timestamp in milliseconds and represents UTC time. When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Range**
    
    To obtain the value, see [Querying the Restoration Time Range] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowBackupRestoreTime.html).
    
    **Default Value**
    
    N/A
  --database_name
    optional    string    query    **Definition**
    
    Database name. Fuzzy match is supported.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --table_name
    optional    string    query    **Definition**
    
    Table name. Fuzzy match is supported.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowRestoreAvailableTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowRestoreAvailableTables --skeleton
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
    "database_name": "value",
    "last_table_info": "value",
    "restore_time": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowRestoreAvailableTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_tables
    integer    **Definition**
    
    Total number of tables in an instance.
    
    **Range**
    
    N/A
  databases.[N].name
    string    Database name.
  databases.[N].total_tables
    integer    Total number of tables.
  databases.[N].tables.[N].name
    string    Table name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "name": "test_db_1",
      "tables": [
        {
          "name": "t3"
        }
      ],
      "total_tables": 1
    }
  ],
  "total_tables": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
