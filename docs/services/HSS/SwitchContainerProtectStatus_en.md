# SwitchContainerProtectStatus

This API is used to switch the protection status.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/switch-version`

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
    required    string    body    Payment mode. The options are as follows:
      - packet_cycle: yearly/monthly
    - on_demand: pay-per-use
  --host_id_list.[N]
    required    array<string>    body    Server list
  --version
    required    string    body    Enabled edition. Its value can be:
      - **hss.version.null**: none
      - **hss.version.container.enterprise**: container edition
  --resource_id
    optional    string    body    Instance ID
  --tags.[N].key
    optional    string    body    **Definition**
    Key.
    **Range**
    Each tag key can contain a maximum of 128 Unicode characters. The **key** cannot be left blank.
  --tags.[N].value
    optional    string    body    **Definition**
    Value.
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SwitchContainerProtectStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SwitchContainerProtectStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": "packet_cycle",
    "host_id_list": [
      {}
    ],
    "resource_id": "xxx",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "version": "hss.version.container.enterprise"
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
hcloud HSS SwitchContainerProtectStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
