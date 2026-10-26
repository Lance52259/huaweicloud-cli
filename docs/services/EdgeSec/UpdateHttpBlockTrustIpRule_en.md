# UpdateHttpBlockTrustIpRule

This API is used to update an IP address blacklist or whitelist rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/blocktrustip-rule/{{rule_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    Protection rule ID.
  --name
    required    string    body    Rule name
  --white
    required    integer    body    - 0: Block
    - 1: Allow
    - 2: Record only
  --addr
    optional    string    body    IP address/address segment. At least one IP address/address segment or IP address group ID must be specified.
  --description
    optional    string    body    Rule description, which contains a maximum of 512 characters.
  --followed_action_id
    optional    string    body    Attack penalty rule ID
  --ip_group_id
    optional    string    body    IP address group ID. At least one IP address/address segment or IP address group ID must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpBlockTrustIpRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpBlockTrustIpRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "addr": "value",
    "description": "value",
    "followed_action_id": "value",
    "ip_group_id": "value",
    "name": "value",
    "white": 1
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec UpdateHttpBlockTrustIpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  addr
    string    IP address/address segment
  description
    string    Rule description
  followed_action_id
    string    Attack penalty rule ID
  id
    string    Rule ID.
  ip_group
    string    -
  ip_group.create_time
    integer    Timestamp when an IP address group is created
  ip_group.description
    string    IP address group description
  ip_group.id
    string    IP address group ID
  ip_group.ips
    array    IP address/address segment list
  ip_group.name
    string    IP address group name
  ip_group.size
    integer    IP address/address segment size
  name
    string    Rule name.
  policy_id
    string    ID of the policy to which the rule belongs
  policy_name
    string    Name of the policy to which the rule belongs
  status
    integer    Rule status:
    - 0: disabled
    - 1: enabled
  timestamp
    integer    Time when a rule is created
  white
    integer    - 0: Block
    - 1: Allow
    - 2: Record only
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
