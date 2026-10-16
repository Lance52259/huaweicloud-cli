# BindGlobalEips

This API is used to bind global EIPs to a connect gateway.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/binding-global-eips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connect_gateway_id
    required    string    path    Specifies the connect gateway ID.
  --gcb_id
    optional    string    body    Specifies the global connection bandwidth ID.
  --global_eips.[N].global_eip_id
    optional    string    body    Specifies the global EIP ID.
  --global_eips.[N].type
    optional    string    body    Specifies the subnet type of the global EIP.
```

## Examples

1. Run `hcloud DC BindGlobalEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC BindGlobalEips --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "gcb_id": "value",
    "global_eips": [
      {
        "global_eip_id": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC BindGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  global_eips
    string    -
  global_eips.address_family
    string    Specifies the address family of the global EIP.
  global_eips.cidr
    string    Specifies the global EIP and its subnet mask.
  global_eips.created_time
    string    Specifies the time when the global EIP was bound.
  global_eips.error_message
    string    Specifies the cause of the failure to bind the global EIP.
  global_eips.gcb_id
    string    Specifies the global connection bandwidth ID.
  global_eips.global_eip_id
    string    Specifies the global EIP ID.
  global_eips.global_eip_segment_id
    string    Specifies the ID of the global EIP range.
  global_eips.ie_vtep_ip
    string    Specifies the VTEP IP address of the CloudPond cluster.
  global_eips.status
    string    Specifies whether the global EIP has been bound.
  global_eips.type
    string    Specifies the global EIP type. The value can be **IP_ADDRESS** or **IP_SEGMENT**.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "global_eips": {
    "address_family": "string",
    "cidr": "string",
    "created_time": "string",
    "error_message": "string",
    "gcb_id": "string",
    "global_eip_id": "string",
    "global_eip_segment_id": "string",
    "ie_vtep_ip": "string",
    "status": "ACTIVE",
    "type": "IP_ADDRESS"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
