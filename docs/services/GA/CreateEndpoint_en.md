# CreateEndpoint

This API is used to add an endpoint.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_group_id
    required    string    path    Specifies the endpoint group ID.
  --endpoint.ip_address
    required    string    body    Specifies the IP address of the endpoint.
  --endpoint.resource_id
    required    string    body    Specifies the endpoint ID, for example, EIP ID.
  --endpoint.resource_type
    required    string    body    The endpoint type. Value range:
    - **EIP**: EIPs in your account
    - **ECS**: ECSs on a private network in your account
    - **ELB**: Load balancers on a private network in your account
    - **CUSTOM_IP**: Public IP addresses outside the cloud
    - **CUSTOM_DOMAIN_NAME**: Public domain names outside the cloud
    - **CUSTOM_EIP**: EIPs in the current region
  --endpoint.weight
    optional    integer    body    Specifies the weight of the endpoint based on which the listener distributes traffic.
```

## Examples

1. Run `hcloud GA CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateEndpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "endpoint": {
      "ip_address": "value",
      "resource_id": "value",
      "resource_type": "value",
      "weight": 1
    }
  },
  "path": {
    "endpoint_group_id": "value"
  }
}
```

```bash
hcloud GA CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "endpoint": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "health_state": "HEALTHY",
    "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
    "ip_address": "208.182.11.121",
    "resource_id": "08155cd2-5897-49be-933f-eec757fd4010",
    "resource_type": "EIP",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z",
    "weight": 10
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
