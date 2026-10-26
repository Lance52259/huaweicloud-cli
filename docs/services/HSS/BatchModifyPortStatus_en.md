# BatchModifyPortStatus

This API is used to modify the open port status.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/asset/batch-modify-port-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --data_list.[N].agent_id
    optional    string    body    **Definition**
    agent id
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --data_list.[N].container_id
    optional    string    body    **Definition**
    Container ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --data_list.[N].host_id
    optional    string    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --data_list.[N].port
    optional    integer    body    **Definition**
    Local port number.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,147,483,647.
    **Default Value**
    N/A
  --data_list.[N].port_type
    optional    string    body    **Definition**
    Port type.
    **Constraints**
    N/A
    **Range**
    - TCP
    - UDP
    
    **Default Value**
    N/A
  --operate_type
    optional    string    body    **Definition**
    Whether a port is ignored.
    **Constraints**
    N/A
    **Range**
    - **ignore**: Ignore
    - **not_ignore**: unignore
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchModifyPortStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchModifyPortStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_list": [
      {
        "agent_id": "value",
        "container_id": "value",
        "host_id": "value",
        "port": 1,
        "port_type": "value"
      }
    ],
    "operate_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS BatchModifyPortStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
