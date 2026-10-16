# ListAgentStatus

This API is used to query the agent history status list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/agent/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    query    **Definition**
    Unique ID of an agent.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --abnormal_reason
    optional    string    query    **Definition**
    Exception cause.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
    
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

1. Run `hcloud HSS ListAgentStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAgentStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "abnormal_reason": "value",
    "agent_id": "value",
    "agent_status": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListAgentStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of records.
    **Range**
    Minimum value:0; maximum value: 10
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    The options are as follows:
    - **online**
    - **offline**
    - **agent_protect_interrupted**
  data_list.[N].status_time
    integer    **Definition**
    Agent status time, which is a timestamp. The default unit is millisecond.
    **Range**
    0-4824695185000
  data_list.[N].abnormal_reason
    string    **Definition**
    Exception cause.
    **Range**
    The value can contain 0 to 512 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "abnormal_reason": "Silencing",
      "agent_status": "online",
      "status_time": 1739341824380
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
