# UpdateAccessPolicy

Updates a specified access policy.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/access-policy/{{access_policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_policy_id
    required    string    path    Access policy ID.
  --ip_white_list.[N].ip_address
    optional    string    body    IP address.
  --ip_white_list.[N].subnet_mask
    optional    string    body    Subnet mask.
  --is_block_all
    optional    boolean    body    Whether the IP address whitelist prohibits access from all IP addresses.
  --is_enable
    optional    boolean    body    Whether the IP address whitelist takes effect.
  --operation_type
    optional    string    body    Operation type.
    - **ADD_IP**: adding an IP address
    - **DELETE_IP**: deleting an IP address
```

## Examples

1. Run `hcloud Workspace UpdateAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ip_white_list": [
      {
        "ip_address": "value",
        "subnet_mask": "value"
      }
    ],
    "is_block_all": true,
    "is_enable": true,
    "operation_type": "value"
  },
  "path": {
    "access_policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
