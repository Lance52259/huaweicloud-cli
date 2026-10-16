# ShowHttpIpGroups

This API is used to query IP address groups.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/ip-groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --ip
    optional    string    query    IP address/range
  --name
    optional    string    query    IP address group name
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

1. Run `hcloud EdgeSec ShowHttpIpGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpIpGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "ip": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpIpGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Detailed information about the IP address group.
  items.description
    string    IP address group remarks
  items.id
    string    IP address group ID.
  items.ips
    string    IP address/range.
  items.name
    string    IP address group name
  items.rules
    array    List of policies and rules that use the IP address group.
  items.rules.policy_id
    string    Policy ID.
  items.rules.policy_name
    string    Policy name.
  items.rules.rule_id
    string    Rule ID in the policy.
  items.rules.rule_name
    string    Rule name in the policy.
  items.size
    string    IP address/address segment size
  items.timestamp
    integer    Time when the IP address group was created.
  total
    integer    Total number of IP address groups
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "string",
      "id": "string",
      "ips": "string",
      "name": "string",
      "rules": [
        {
          "policy_id": "string",
          "policy_name": "string",
          "rule_id": "string",
          "rule_name": "string"
        }
      ],
      "size": "string",
      "timestamp": 0
    }
  ],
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
