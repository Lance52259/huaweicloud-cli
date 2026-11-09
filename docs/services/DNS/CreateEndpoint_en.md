# CreateEndpoint

This API is used to create an endpoint.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --direction
    required    string    body    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  --ipaddresses.[N].subnet_id
    required    string    body    Subnet ID
  --name
    required    string    body    Endpoint name.
    It can contain 1 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --region
    required    string    body    Region of the subnet
  --ipaddresses.[N].ip
    optional    string    body    Custom IP address, which must fall into the subnet
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "direction": "string",
    "ipaddresses": [
      {
        "ip": "string",
        "subnet_id": "string"
      }
    ],
    "name": "string",
    "region": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  endpoint.id
    string    Endpoint ID, which is a UUID used to identify the endpoint
  endpoint.name
    string    Endpoint name
  endpoint.direction
    string    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  endpoint.status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  endpoint.vpc_id
    string    ID of the VPC to which the endpoint belongs.
  endpoint.ipaddress_count
    integer    Number of IP addresses of the endpoint
  endpoint.resolver_rule_count
    integer    Number of endpoint rules in the endpoint.
    This parameter is returned only for outbound endpoints.
  endpoint.create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  endpoint.update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "endpoint": {
    "create_time": "2019-03-27T12:25:43.181",
    "direction": "inbound",
    "id": "ff80808169bf16c70169bf1d02270000",
    "ipaddress_count": 0,
    "name": "poi-1",
    "resolver_rule_count": 0,
    "status": "PENDING_CREATE",
    "update_time": "2019-03-27T12:25:43.181",
    "vpc_id": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
