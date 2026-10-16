# UpdateAlarmWhiteListHost

This API is used to edit information about hosts in the alarm whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/event/white-list/alarm`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --rule_id
    required    string    body    **Definition**
    Rule ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 36 characters.
    **Default Value**
    N/A
  --agent_ids.[N]
    optional    array<string>    body    agentID
  --instance_ids.[N]
    optional    array<string>    body    Instance ID.
  --scope
    optional    boolean    body    **Definition**
    Whether to select all servers.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
```

## Examples

1. Run `hcloud HSS UpdateAlarmWhiteListHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateAlarmWhiteListHost --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "instance_ids": [
      {}
    ],
    "rule_id": "value",
    "scope": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateAlarmWhiteListHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
