# BindGlobalEips

This API is used to bind global EIPs to a connect gateway.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/binding-global-eips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC BindGlobalEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC BindGlobalEips --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "gcb_id": "2646b256-3cfe-421b-ae8b-9fd7c4114284",
    "global_eips": [
      {
        "global_eip_id": "2646b256-3cfe-421b-ae8b-9fd7c4114284",
        "type": "IP_ADDRESS"
      }
    ]
  },
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC BindGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID.
  global_eips.global_eip_id
    string    Specifies the global EIP ID.
  global_eips.global_eip_segment_id
    string    Specifies the ID of the global EIP range.
  global_eips.status
    string    Specifies whether the global EIP has been bound.
  global_eips.type
    string    Specifies the global EIP type. The value can be **IP_ADDRESS** or **IP_SEGMENT**.
  global_eips.error_message
    string    Specifies the cause of the failure to bind the global EIP.
  global_eips.cidr
    string    Specifies the global EIP and its subnet mask.
  global_eips.address_family
    string    Specifies the address family of the global EIP.
  global_eips.ie_vtep_ip
    string    Specifies the VTEP IP address of the CloudPond cluster.
  global_eips.created_time
    string    Specifies the time when the global EIP was bound.
  global_eips.gcb_id
    string    Specifies the global connection bandwidth ID.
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
