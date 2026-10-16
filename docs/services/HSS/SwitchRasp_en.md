# SwitchRasp

This API is used to enable or disable application protection, select the protection policy to be enabled, select the server to be protected, and deliver the protection policy. You can enter the port number to update the protection port. If protection is disabled, the policy is cleared.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/rasp/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud HSS SwitchRasp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SwitchRasp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_status": true,
    "app_type": "value",
    "auto_attach": true,
    "host_id_list": [
      {}
    ],
    "policy_id": "value",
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

```bash
hcloud HSS SwitchRasp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
