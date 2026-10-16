# BatchCreateSubNetworkInterfaceTags

This API is used to add tags to a specified supplementary network interface in batches.
This API is idempotent. When you are creating tags with duplicate keys in the request body, an error is reported. During tag creation, duplicate keys are not allowed. If a key already exists in the database, its value will be overwritten.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sub_network_interface_id
    required    string    path    **Definition**
    ID of a supplementary network interface.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].key
    required    string    body    Tag key.
    The key of the same resource must be unique.
  --tags.[N].value
    required    string    body    Tag value
  --sys_tags.[N].key
    optional    string    body    Tag key.
    The key of the same resource must be unique.
  --sys_tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. Run `hcloud VPC BatchCreateSubNetworkInterfaceTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchCreateSubNetworkInterfaceTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "sub_network_interface_id": "value"
  }
}
```

```bash
hcloud VPC BatchCreateSubNetworkInterfaceTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
