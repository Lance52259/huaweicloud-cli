# ListAgentsInstallCondition

Queries the details about the installation of monitoring plug-ins on a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_name
    optional    string    query    Desktop name.
  --desktop_pool_id
    optional    string    query    Desktop pool ID.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --ip_address
    optional    string    query    IP address.
  --is_installed
    optional    boolean    query    Whether the plug-in has been installed.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --status
    optional    string    query    Desktop status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListAgentsInstallCondition --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAgentsInstallCondition --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_id": "value",
    "desktop_name": "value",
    "desktop_pool_id": "value",
    "enterprise_project_id": "value",
    "ip_address": "value",
    "is_installed": true,
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListAgentsInstallCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agents_condition.[N].desktop_id
    string    Desktop ID.
  agents_condition.[N].desktop_name
    string    Desktop name.
  agents_condition.[N].desktop_pool_id
    string    Desktop pool ID.
  agents_condition.[N].status
    string    Desktop running status.
  agents_condition.[N].task_status
    string    Task status of the desktop.
  agents_condition.[N].ip_address
    string    IP address.
  agents_condition.[N].enterprise_project_id
    string    Enterprise project ID.
  agents_condition.[N].process
    integer    Desktop task progress. The value ranges from 0 to 100, or is **null**. **null** indicates that there is no task on the desktop. The value from 0 to 100 indicates the task progress percentage.
  agents_condition.[N].agent_info.[N].agent_name
    string    Plug-in name.
  agents_condition.[N].agent_info.[N].agent_version
    string    Plug-in version.
  agents_condition.[N].agent_info.[N].is_installed
    boolean    Whether to install the plug-in.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agents_condition": [
    {
      "agent_info": [
        {
          "agent_name": "string",
          "agent_version": "string",
          "is_installed": true
        }
      ],
      "desktop_id": "string",
      "desktop_name": "string",
      "desktop_pool_id": "string",
      "enterprise_project_id": "string",
      "ip_address": "string",
      "process": 0,
      "status": "string",
      "task_status": "string"
    }
  ],
  "total_count": 2147483647
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
