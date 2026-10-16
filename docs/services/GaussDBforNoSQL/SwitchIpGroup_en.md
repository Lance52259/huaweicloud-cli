# SwitchIpGroup

This API is used to set the IP address access blacklist and whitelist for the instance load balancer.  You can select only one of the blacklist and whitelist. The previous settings are overwritten each time this API is called.  After the function is disabled, the source IP address of the connection is not restricted.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/lb/access-control`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enabled
    required    boolean    body    true: enabled. false: disabled.
  --ip_groups.[N].ip
    required    string    body    IP address or network segment. IPv4 and IPv6 are supported.
  --type
    required    string    body    Type option. The options are as follows: - whiteList: indicates the whitelist. Only the specified IP address or network segment can be accessed. - blackList: indicates the blacklist. The specified IP address or network segment cannot be accessed.
  --ip_groups.[N].description
    optional    string    body    Remarks. The value contains a maximum of 255 characters.
```

## Examples

1. Run `hcloud GaussDBforNoSQL SwitchIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SwitchIpGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled": true,
    "ip_groups": [
      {
        "description": "value",
        "ip": "value"
      }
    ],
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL SwitchIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
