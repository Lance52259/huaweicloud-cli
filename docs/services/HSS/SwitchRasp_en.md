# SwitchRasp

This API is used to enable or disable application protection, select the protection policy to be enabled, select the server to be protected, and deliver the protection policy. You can enter the port number to update the protection port. If protection is disabled, the policy is cleared.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/rasp/status`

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
  --app_status
    required    boolean    body    Application protection switch status
  --host_id_list.[N]
    required    array<string>    body    HostId list
  --app_type
    optional    string    body    Application protection type
  --auto_attach
    optional    boolean    body    Dynamic protection switch status
  --policy_id
    optional    string    body    Policy ID
  --rasp_port_list.[N]
    optional    array<integer>    body    RASP port list. The list elements correspond to host_id_list. This parameter takes effect when app_status is set to true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SwitchRasp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SwitchRasp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_status": true,
    "app_type": "java",
    "auto_attach": true,
    "host_id_list": [
      {}
    ],
    "policy_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "rasp_port_list": [
      {}
    ]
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
hcloud HSS SwitchRasp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
