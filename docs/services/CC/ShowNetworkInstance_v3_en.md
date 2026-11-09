# ShowNetworkInstance

This API is used to query the details about a network instance.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/network-instances/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud CC ShowNetworkInstance/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  network_instance.id
    string    Instance ID.
  network_instance.name
    string    Instance name.
  network_instance.description
    string    Resource description. Angle brackets (<>) are not allowed.
  network_instance.domain_id
    string    ID of the account that the instance belongs to.
  network_instance.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  network_instance.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  network_instance.cloud_connection_id
    string    Cloud connection ID.
  network_instance.instance_id
    string    ID of the network instance (VPC or virtual gateway).
  network_instance.instance_domain_id
    string    ID of the account that the network instance (VPC or virtual gateway) belongs to.
  network_instance.region_id
    string    Region ID.
  network_instance.project_id
    string    Project ID.
  network_instance.status
    string    Status of the network instance.
    
    - **ACTIVE**: The processing is successful.
    - **PENDING**: The network instance is being processed.
    - **ERROR**: The processing failed.
  network_instance.type
    string    Type of the network instance.
    
    - **vpc**: a VPC
    - **vgw**: a virtual gateway
  network_instance.cidrs.[N]
    array<string>    CIDR block routes advertised by the network instance.
```

## Output Examples

### Successful response example (HTTP 200)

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
  "request_id": "b961d5fcda6b993b5b750f1b96e484e0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
