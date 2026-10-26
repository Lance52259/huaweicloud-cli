# ModifyNetwork

Modify network information, such as network name, network description, QOS specification.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/networks/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Indicates the network ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --vpc_id
    required    string    body    Indicates the VPC ID.
  --description
    optional    string    body    Indicates the network description. The value can contain 0 to 1024 characters. Angle brackets (<>) are not allowed.
  --ipv4_primary_dns
    optional    string    body    Indicates the IPv4 address of the preferred DNS server.
  --ipv4_second_dns
    optional    string    body    Indicates the IPv4 address of the alternate DNS server.
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --ipv6_primary_dns
    optional    string    body    Indicates the IPv6 address of the preferred DNS server.
  --ipv6_second_dns
    optional    string    body    Indicates the IPv6 address of the alternate DNS server.
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --name
    optional    string    body    Indicates the network name. The value can contain 1 to 64 characters. Only Chinese characters, letters, digits, hyphens (-), and underscores (_) are allowed.
  --qos_id
    optional    string    body    Indicates the ID of an associated QoS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "name": "value",
    "qos_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "73310536-155d-4b6c-af84-5228b7fb6088"
}
```

## Common Error Codes

No built-in error code data for this service.
