# CreateTransitIp

This API is used to assign a transit IP address.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/private-nat/transit-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --transit_ip.virsubnet_id
    required    string    body    Specifies the subnet ID of the current project.
  --transit_ip.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project that is associated with the transit IP address when the transit IP address is being assigned.
  --transit_ip.ip_address
    optional    string    body    Specifies the transit IP address.
  --transit_ip.tags.[N].key
    optional    string    body    Specifies the tag key.
  --transit_ip.tags.[N].value
    optional    string    body    Specifies the tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT CreateTransitIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT CreateTransitIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "transit_ip": {
      "enterprise_project_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1",
      "ip_address": "192.168.1.68",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "virsubnet_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT CreateTransitIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  transit_ip.id
    string    Specifies the ID of the transit IP address.
  transit_ip.project_id
    string    Specifies the project ID.
  transit_ip.network_interface_id
    string    Specifies the network interface ID of the transit IP address.
  transit_ip.ip_address
    string    Specifies the transit IP address.
  transit_ip.created_at
    string    Specifies when the transit IP address was assigned. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  transit_ip.updated_at
    string    Specifies when the transit IP address was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  transit_ip.virsubnet_id
    string    Specifies the subnet ID of the current tenant. Constraint: Either this parameter or transit_subnet_id must be specified. The default value is an empty string.
  transit_ip.tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  transit_ip.tags.[N].value
    string    Specifies the request ID.
  transit_ip.gateway_id
    string    Specifies the ID of the private NAT gateway associated with the transit IP address.
  transit_ip.enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the transit IP address when the transit IP address is being assigned.
  transit_ip.status
    string    Specifies the transit IP address status.
    The value can be:
    - ACTIVE: The transit IP address is running properly.
    - FROZEN: The transit IP address is frozen.
    - INACTIVE: The transit IP address is inactive.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "747a911c17067a39692f75ac146fb47e",
  "transit_ip": {
    "created_at": "2019-04-29T02:16:09",
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
    "id": "a2845109-3b2f-4627-b08f-09a726c0a6e7",
    "ip_address": "192.168.1.58",
    "network_interface_id": "adebbdca-8c26-4c14-b34f-3f53cd2c42f2",
    "project_id": "da261828016849188f4dcc2ef94d9da9",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "updated_at": "2019-04-29T02:16:09",
    "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
