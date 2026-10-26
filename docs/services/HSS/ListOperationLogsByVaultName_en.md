# ListOperationLogsByVaultName

This API is used to query the list of backup and restoration tasks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/backup/operation-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page.
  --offset
    required    integer    query    Start time of the query.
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
    optional    integer    query    Query time range
  --resource_name
    optional    string    query    Server name
  --status
    optional    string    query    Restoration status. The options are as follows:
      - success
      - skipped
      - failed
      - running
      - timeout:
      - waiting
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListOperationLogsByVaultName --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListOperationLogsByVaultName --skeleton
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
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "resource_name": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListOperationLogsByVaultName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].host_id
    string    Server ID
  data_list.[N].host_name
    string    Server name
  data_list.[N].backup_name
    string    Backup name
  data_list.[N].process
    integer    Restoration progress, in percentage.
  data_list.[N].status
    string    Restoration status. The options are as follows:
      - success:
      - skipped
      - failed
      - running
      - timeout:
      - waiting
  data_list.[N].started_at
    string    Start time of a task.
  data_list.[N].ended_at
    string    Task end time.
  data_list.[N].error_info.code
    string    Error code
  data_list.[N].error_info.message
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_name": "autobk_9",
      "ended_at": "2025-03-06T05:26:18Z",
      "error_info": {
        "code": "",
        "message": ""
      },
      "host_id": "c882e0-c4c1-4e89-b99a-f632",
      "host_name": "ecs-test",
      "process": 100,
      "started_at": "2025-03-06T05:26:18Z",
      "status": "success"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
