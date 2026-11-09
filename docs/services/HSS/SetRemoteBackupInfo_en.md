# SetRemoteBackupInfo

This API is used to enable or disable the remote backup function for Linux servers with WTP enabled.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/wtp/{{host_id}}/set-remote-backup`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Server ID.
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
  --remote_backup
    required    boolean    body    **Definition**
    Whether to enable remote backup.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable remote backup. You need to set **backup_addr** and **backup_host_id**.
    - **false**: Disable remote backup. You do not need to set **backup_addr** or **backup_host_id**.
    
    **Default Value**
    **false**
  --backup_addr
    optional    string    body    **Definition**
    Remote backup address, which must contain the IP address and port number. Format: IP:Port
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --backup_host_id
    optional    string    body    **Definition**
    ID of the remote backup server. The entered remote backup server ID must be the ID of a running backup server.
    **Constraints**
    Use the ListBackupHostsInfo API to query the running remote backup server. In the response body of the ListBackupHostsInfo interface, the **backup_host_id** whose **backup_host_status** is **1** is the ID of the running remote backup server.
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SetRemoteBackupInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SetRemoteBackupInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_addr": "string",
    "backup_host_id": "string",
    "remote_backup": true
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS SetRemoteBackupInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
