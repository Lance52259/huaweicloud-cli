# UpdatePrivateDnat

This API is used to update a specified DNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/private-nat/dnat-rules/{{dnat_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dnat_rule_id
    required    string    path    Specifies the DNAT rule ID.
  --dnat_rule.description
    optional    string    body    Provides supplementary information about the DNAT rule.
  --dnat_rule.internal_service_port
    optional    string    body    Specifies the port number of the backend instance.
  --dnat_rule.network_interface_id
    optional    string    body    Specifies the network interface ID. Network interfaces of an ECS, load balancer, or virtual IP address are supported.
  --dnat_rule.private_ip_address
    optional    string    body    Specifies the private IP address of the backend instance.
  --dnat_rule.protocol
    optional    string    body    Specifies the protocol type.
    TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY are 6, 17, and 0, respectively.
  --dnat_rule.transit_ip_id
    optional    string    body    Specifies the ID of the transit IP address.
  --dnat_rule.transit_service_port
    optional    string    body    Specifies the port number of the transit IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT UpdatePrivateDnat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT UpdatePrivateDnat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dnat_rule": {
      "description": "dnat rule description",
      "internal_service_port": "80",
      "network_interface_id": "95df1b88-d9bc-4edd-a808-a771dd4ded32",
      "private_ip_address": "192.168.1.1",
      "protocol": "tcp",
      "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "transit_service_port": "80"
    }
  },
  "path": {
    "dnat_rule_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT UpdatePrivateDnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dnat_rule.id
    string    Specifies the DNAT rule ID.
  dnat_rule.project_id
    string    Specifies the project ID.
  dnat_rule.description
    string    Provides supplementary information about the DNAT rule.
  dnat_rule.transit_ip_id
    string    Specifies the ID of the transit IP address.
  dnat_rule.gateway_id
    string    Specifies the private NAT gateway ID.
  dnat_rule.network_interface_id
    string    Specifies the port ID of the resource that the NAT gateway is bound to. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rule.type
    string    Specifies the backend resource type of the DNAT rule.
    The type can be:
    - COMPUTE: The backend resource is a compute instance.
    - VIP: The backend resource is a virtual IP address.
    - ELB: The backend resource is a v2 load balancer.
    - ELBv3: The backend resource is a v3 load balancer.
    - CUSTOMIZE: The backend resource is a user-defined IP address.
  dnat_rule.protocol
    string    Specifies the protocol type.
    TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY are 6, 17, and 0, respectively.
  dnat_rule.private_ip_address
    string    Specifies the port IP address that the NAT gateway uses. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rule.internal_service_port
    string    Specifies the port number of the resource, which can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rule.transit_service_port
    string    Specifies the port number of the transit IP address.
  dnat_rule.enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the DNAT rule when the DNAT rule is being created.
  dnat_rule.created_at
    string    Specifies when the DNAT rule was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  dnat_rule.updated_at
    string    Specifies when the DNAT rule was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  dnat_rule.status
    string    Specifies the DNAT rule status of a private NAT gateway.
    The value can be:
    - ACTIVE: The DNAT rule is running properly.
    - FROZEN: The DNAT rule is frozen.
    - INACTIVE: The DNAT rule is inactive.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dnat_rule": {
    "created_at": "2019-04-29T07:10:01",
    "description": "dnat rule description",
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
    "id": "24dd6bf5-48f2-4915-ad0b-5bb111d39c83",
    "internal_service_port": "0",
    "network_interface_id": "dae9393a-b536-491c-a5a2-72edc1104707",
    "private_ip_address": "192.168.1.72",
    "project_id": "da261828016849188f4dcc2ef94d9da9",
    "protocol": "any",
    "status": "ACTIVE",
    "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
    "transit_service_port": "0",
    "type": "COMPUTE",
    "updated_at": "2019-04-29T07:10:01"
  },
  "request_id": "747a911c17067a39692f75ac146fb47e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
