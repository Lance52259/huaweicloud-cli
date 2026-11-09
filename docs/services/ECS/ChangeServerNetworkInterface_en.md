# ChangeServerNetworkInterface

This API is used to update the attributes of a specified NIC for an ECS. Currently, only the NIC IP address can be updated.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface/{{port_id}}/change-network-interface`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    Specifies the NIC ID.
  --server_id
    required    string    path    Specifies the ECS ID.
  --ip_address
    optional    string    body    Specifies the subnet ID in UUID format. This parameter must be specified when the IPv4 address is updated. It can be left blank when the IPv6 address is updated.
    
    Note:
    - Either ip_address or ipv6_address must be specified.
    - ip_address and ipv6_address cannot be specified at the same time.
  --ipv6_address
    optional    string    body    Specifies the IPv6 address. If this parameter is an empty string, a random IPv6 address of a NIC is updated.
    
    Note:
    - Either ipv6_address or ip_address must be specified.
    - ipv6_address and ip_address cannot be specified at the same time.
  --subnet_id
    optional    string    body    Specifies the subnet ID in UUID format. This parameter must be specified when the IPv4 address is updated. It can be left blank when the IPv6 address is updated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ChangeServerNetworkInterface --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ChangeServerNetworkInterface --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_address": "192.168.1.159",
    "ipv6_address": "2001:db8:a583:578:192:168:1:159",
    "subnet_id": "7bf939cc-167f-49d5-a933-9cca504210ab"
  },
  "path": {
    "port_id": "value",
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ChangeServerNetworkInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the NIC ID.
  subnet_id
    string    Specifies the subnet ID.
  ip_address
    string    Specifies the IPv4 address of a NIC.
  ipv6_address
    string    Specifies the IPv6 address of a NIC. This parameter is not returned for NICs without the IPv6 protocol enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "6bcb3ac6-c5f7-45a8-b6df-aadc6839c2d9",
  "ip_address": "192.168.1.159",
  "ipv6_address": "2001:db8:a583:578:192:168:1:159",
  "subnet_id": "7bf939cc-167f-49d5-a933-9cca504210ab"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
