# AddPolicy

This API is used to add a protection policy. It specifies a protection policy, including the policy name, rule enabling status, protection action, and detection rule configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/rasp/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_name
    required    string    query    Policy name
  --enterprise_project_id
    optional    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
  --os_type
    optional    string    query    OS type. Its value can be:
    - Linux
    - Windows
  --feature_list.[N].chk_feature_id
    optional    integer    body    Detection feature rule ID
  --feature_list.[N].enabled
    optional    integer    body    Enabled status. 0: disabled; 1: enabled.
  --feature_list.[N].feature_configure
    optional    string    body    Checking feature rule configurations
  --feature_list.[N].protective_action
    optional    integer    body    Protection action: **1** (detect) or **2** (detect and block, or block)
```

## Examples

1. Run `hcloud HSS AddPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "feature_list": [
      {
        "chk_feature_id": 1,
        "enabled": 1,
        "feature_configure": "value",
        "protective_action": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "os_type": "value",
    "policy_name": "value"
  }
}
```

```bash
hcloud HSS AddPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
