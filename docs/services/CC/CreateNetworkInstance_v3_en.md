# CreateNetworkInstance

This API is used to create a network instance.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/network-instances`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --network_instance.cidrs.[N]
    required    array<string>    body    CIDR block routes advertised by the network instance.
  --network_instance.cloud_connection_id
    required    string    body    Cloud connection ID.
  --network_instance.instance_id
    required    string    body    ID of the network instance (VPC or virtual gateway).
  --network_instance.project_id
    required    string    body    Project ID.
  --network_instance.region_id
    required    string    body    Region ID.
  --network_instance.type
    required    string    body    Type of the network instance to be loaded to a cloud connection.
    
    - **vpc**: VPC
    - **vgw**: virtual gateway
  --network_instance.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --network_instance.instance_domain_id
    optional    string    body    ID of the account that the network instance (VPC or virtual gateway) belongs to.
  --network_instance.name
    optional    string    body    Instance name.
```

## Examples

1. Run `hcloud CC CreateNetworkInstance/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateNetworkInstance/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "network_instance": {
      "cidrs": [
        {}
      ],
      "cloud_connection_id": "value",
      "description": "value",
      "instance_domain_id": "value",
      "instance_id": "value",
      "name": "value",
      "project_id": "value",
      "region_id": "value",
      "type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateNetworkInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "network_instance": {
    "cidrs": [
      "192.168.1.0/24"
    ],
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T09:33:15Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_domain_id": "",
    "instance_id": "XXX",
    "name": "",
    "project_id": "XXX",
    "region_id": "region-abc",
    "status": "ACTIVE",
    "type": "vpc",
    "updated_at": "2023-09-20T09:33:16Z"
  },
  "request_id": "c8fe3d71352e273915bfbd74ce58368a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
