# SwitchWebTamperProtectStatus

Enabling/Disabling Container WTP Protection

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/webtamper/protection-config/status`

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
  --charging_mode
    required    string    body    Billing mode, which is required when protection is enabled. The value of container WTP is fixed to **packet_cycle**.
  --operate_type
    required    string    body    Operation type. (**open**: Enabled. **close**: Disabled.)
  --protection_config_id_list.[N]
    required    array<string>    body    List of IDs of the protection configurations to be operated.
  --type
    required    string    body    Protection type.
  --resource_id_list.[N]
    optional    array<string>    body    Quota ID list, which is required when protection is enabled. If the list is not specified when protection is enabled, the quota is randomly bound.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SwitchWebTamperProtectStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SwitchWebTamperProtectStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": "packet_cycle",
    "operate_type": "close",
    "protection_config_id_list": [
      {}
    ],
    "resource_id_list": [
      {}
    ],
    "type": "container_wtp"
  },
  "path": {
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
hcloud HSS SwitchWebTamperProtectStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
