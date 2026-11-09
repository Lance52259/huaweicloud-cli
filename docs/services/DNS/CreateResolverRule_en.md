# CreateResolverRule

This API is used to create an endpoint rule.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/resolverrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    body    Zone
  --endpoint_id
    required    string    body    ID of the endpoint to which the current rule belongs
  --name
    required    string    body    Rule name.
    It can contain 1 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --ipaddresses.[N].ip
    optional    string    body    IP address
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateResolverRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateResolverRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_name": "string",
    "endpoint_id": "string",
    "ipaddresses": [
      {
        "ip": "string"
      }
    ],
    "name": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateResolverRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  resolver_rule.id
    string    ID of an endpoint rule
  resolver_rule.name
    string    Rule name
  resolver_rule.domain_name
    string    Domain name
  resolver_rule.endpoint_id
    string    ID of the endpoint to which the current rule belongs
  resolver_rule.status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  resolver_rule.rule_type
    string    Rule type. This parameter is reserved. The default value is **FORWARD**.
  resolver_rule.ipaddress_count
    integer    Number of IP addresses in the endpoint rule
  resolver_rule.create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  resolver_rule.update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "resolver_rule": {
    "create_time": "2020-10-18T12:27:31.448",
    "domain_name": "www.example.com",
    "endpoint_id": "8a36f60a753badb401753bade3400001",
    "id": "8a36f60a753badb401753bade3400002",
    "ipaddress_count": 2,
    "name": "rule-xxx",
    "rule_type": "FORWARD",
    "status": "ACTIVE",
    "update_time": "2020-10-18T12:27:31.448"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
