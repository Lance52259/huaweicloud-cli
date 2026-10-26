# ListBackupHostsInfo

This API is used to query the remote backup server list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/wtp/backup-hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --is_run
    optional    boolean    query    **Definition**
    Whether to display only the remote backup servers with online agents
    **Constraints**
    N/A
    **Range**
    - **true**: Only remote backup servers whose agent status is online are displayed.
    - **false**: The remote backup servers with all agent states are displayed.
    
    **Default Value**
    false
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListBackupHostsInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBackupHostsInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "is_run": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListBackupHostsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].backup_host_ip
    string    **Definition**
    Backup server IP address
    **Range**
    Length: 0 to 256 characters
  data_list.[N].backup_host_port
    integer    **Definition**
    Backup server port
    **Range**
    Minimum value: 0; maximum value: 65535
  data_list.[N].backup_dir
    string    **Definition**
    Backup path
    **Range**
    Length: 0 to 256 characters
  data_list.[N].backup_host_status
    integer    **Definition**
    Backup status
    **Range**
    - **-1**: startup failed
    - **0**: not started
    - **1**: running
    - **2**: starting
  data_list.[N].backup_host_name
    string    **Definition**
    Name of the remote backup server
    **Range**
    Length: 0 to 256 characters
  data_list.[N].backup_host_id
    string    **Definition**
    ID of the remote backup server
    **Range**
    Length: 0 to 256 characters
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_dir": "/back",
      "backup_host_id": "96ae7317-b5c4-4bc8-aa90-eda53f23e99e",
      "backup_host_ip": "192.168.1.1",
      "backup_host_name": "backup_host_name",
      "backup_host_port": 8080,
      "backup_host_status": 1
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
