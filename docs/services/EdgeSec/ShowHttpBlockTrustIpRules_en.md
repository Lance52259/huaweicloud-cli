# ShowHttpBlockTrustIpRules

This API is used to query IP address blacklist and whitelist rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/blocktrustip-rule`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --addr
    optional    string    query    IP address/IP address segment.
  --name
    optional    string    query    Rule name
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "addr": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpBlockTrustIpRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Protection rule list
  items.addr
    string    IP address/address segment
  items.description
    string    Rule description
  items.followed_action_id
    string    Attack penalty rule ID
  items.id
    string    Rule ID.
  items.ip_group
    string    -
  items.ip_group.create_time
    integer    Timestamp when an IP address group is created
  items.ip_group.description
    string    IP address group description
  items.ip_group.id
    string    IP address group ID
  items.ip_group.ips
    array    IP address/address segment list
  items.ip_group.name
    string    IP address group name
  items.ip_group.size
    integer    IP address/address segment size
  items.name
    string    Rule name.
  items.policy_id
    string    ID of the policy to which the rule belongs
  items.policy_name
    string    Name of the policy to which the rule belongs
  items.status
    integer    Rule status:
    - 0: disabled
    - 1: enabled
  items.timestamp
    integer    Time when a rule is created
  items.white
    integer    - 0: Block
    - 1: Allow
    - 2: Record only
  size
    integer    Number of IP addresses or IP address segments in a protection rule
  total
    integer    Number of protection rules in a policy
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "addr": "string",
      "description": "string",
      "followed_action_id": "string",
      "id": "string",
      "ip_group": {
        "create_time": 0,
        "description": "string",
        "id": "string",
        "ips": [
          "string"
        ],
        "name": "string",
        "size": 0
      },
      "name": "string",
      "policy_id": "string",
      "policy_name": "string",
      "status": 0,
      "timestamp": 0,
      "white": 0
    }
  ],
  "size": 0,
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
