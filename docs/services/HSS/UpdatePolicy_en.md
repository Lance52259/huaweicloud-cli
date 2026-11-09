# UpdatePolicy

This API is used to modify a protection policy, including the policy name, rule status, protection action, and detection rule configuration; and to update the policy on servers where policy has been applied.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/rasp/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    query    Policy ID
  --policy_name
    required    string    query    Policy name
  --enterprise_project_id
    optional    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
  --feature_list.[N].chk_feature_id
    required    integer    body    Detection feature rule ID
  --feature_list.[N].enabled
    required    integer    body    Enabled status. 0: disabled; 1: enabled.
  --feature_list.[N].feature_configure
    required    string    body    Checking feature rule configurations
  --feature_list.[N].protective_action
    required    integer    body    Protection action: **1** (detect) or **2** (detect and block, or block)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdatePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdatePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "feature_list": [
      {
        "chk_feature_id": 1,
        "enabled": 1,
        "feature_configure": "/guiserver/rule/create;/guiserver/rule/update",
        "protective_action": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policy_id": "value",
    "policy_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
