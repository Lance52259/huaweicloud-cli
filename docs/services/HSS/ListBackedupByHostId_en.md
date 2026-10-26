# ListBackedupByHostId

This API is used to query the backup list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/backup/{{host_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --last_days
    optional    integer    query    **Definition**
    Query time range
    **Constraints**
    N/A
    **Range**
    Value range: 1-30
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**
    Backup name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **available**: The backup is available.
    - **protecting**: The backup is being protected.
    - **deleting**: The backup is being deleted.
    - **restoring**: The restoration in progress. 
    - **error**: The backup is abnormal.
    - waiting_protect: The backup is waiting to be protected.
    - waiting_delete: The backup is waiting to be deleted.
    - waiting_restore: The backup is waiting to be restored.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListBackedupByHostId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBackedupByHostId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "last_days": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListBackedupByHostId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].backup_id
    string    **Definition**
    Backup ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].backup_name
    string    **Definition**
    Backup name.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].backup_status
    string    **Definition**
    Backup status.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].os_images_data.[N].image_id
    string    **Definition**
    ID of the registered backup image
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].backup_tag
    integer    **Definition**
    Backup ID.
    **Range**
    - **0**: scheduled period
    - **1**: ransomware encryption
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_id": "id",
      "backup_name": "name",
      "backup_status": "status",
      "backup_tag": 1,
      "create_time": 0,
      "os_images_data": [
        {
          "image_id": "image_id"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
