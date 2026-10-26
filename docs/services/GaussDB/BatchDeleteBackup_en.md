# BatchDeleteBackup

This API is used to delete manual backups in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/backups`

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
  --backup_ids.[N]
    required    array<string>    body    **Definition**
    
    IDs of the manual backups to be deleted.
    To obtain this value, see [Querying Full Backups](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlBackupList.html).
    
    **Constraints**
    
    A maximum of 50 IDs are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB BatchDeleteBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB BatchDeleteBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB BatchDeleteBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_results.[N].backup_id
    string    **Definition**
    
    Backup ID.
    
    **Range**
    
    N/A
  failed_results.[N].error_code
    string    **Definition**
    
    Code returned when a task submission exception occurs.
    
    **Range**
    
    N/A
  failed_results.[N].error_msg
    string    **Definition**
    
    Description returned when a task submission exception occurs.
    
    **Range**
    
    N/A
  success_count
    integer    **Definition**
    
    Number of records deleted.
    
    **Range**
    
    0–50
  failed_count
    integer    **Definition**
    
    Number of backups that failed to be deleted.
    
    **Range**
    
    0–50
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_count": 2,
  "failed_results": [
    {
      "backup_id": "53ad33abe43976054br07",
      "error_code": "DBS.201204",
      "error_msg": "The backup type is not allowed."
    },
    {
      "backup_id": "63ad3439af9776054br07",
      "error_code": "DBS.201203",
      "error_msg": "The backup file does not exist."
    }
  ],
  "success_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
