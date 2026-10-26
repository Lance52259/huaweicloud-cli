# ShowSubNetworkInterfacesQuantity

This API is used to query the number of supplementary network interfaces.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/sub-network-interfaces/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPC ShowSubNetworkInterfacesQuantity/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  sub_network_interfaces
    integer    Number of supplementary network interfaces
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "4a79f1f7-67eb-43be-a8be-eb57ba894f90",
  "sub_network_interfaces": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
