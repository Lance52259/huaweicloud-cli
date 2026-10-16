# UpdateIpWhitelist

This API is used to configure IP address whitelist groups for a specific instance, including creating, disabling, editing, and deleting a whitelist.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instance/{{instance_id}}/whitelist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enable_whitelist
    required    boolean    body    Whether to enable the whitelist. The options are **true** and **false**.
  --whitelist.[N].group_name
    required    string    body    Whitelist group name. A maximum of four groups can be created for each instance.
  --whitelist.[N].ip_list.[N]
    required    array<string>    body    List of IP addresses in the whitelist group. A maximum of 20 IP addresses or IP address ranges can be added to an instance. Separate multiple IP addresses or IP address ranges with commas (,). IP address 0.0.0.0 and IP address range 0.0.0/0 are not supported.
  --instance_id
    optional    string    body    Instance ID
```

## Examples

1. Run `hcloud DCS UpdateIpWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateIpWhitelist --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enable_whitelist": true,
    "instance_id": "value",
    "whitelist": [
      {
        "group_name": "value",
        "ip_list": [
          {}
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateIpWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
