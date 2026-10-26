# SwitchDecoyPortAutoBind

This API is used to enable protection for new servers by default.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/honeypot-port/default-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enable
    required    boolean    query    **Definition**
    Whether it is enabled.
    **Constraints**
    N/A
    **Range**
    -true**
    -false**
    **Default Value**
    false
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. (This field has been deprecated.)
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --linux_policy_id
    optional    string    query    **Definition**
    Linux policy ID. (This field has been discarded.)
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --windows_policy_id
    optional    string    query    **Definition**
    Windows policy ID. (This field has been discarded.)
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SwitchDecoyPortAutoBind --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SwitchDecoyPortAutoBind --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enable": true,
    "enterprise_project_id": "value",
    "linux_policy_id": "value",
    "windows_policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS SwitchDecoyPortAutoBind --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
