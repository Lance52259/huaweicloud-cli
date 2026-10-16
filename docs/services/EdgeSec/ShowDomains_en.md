# ShowDomains

Queries the protection domain name list.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --limit
    optional    integer    query    Number of records on each page of the query list.
  --offset
    optional    integer    query    Query offset.
  --policy_name
    optional    string    query    Policy name.
```

## Examples

1. Run `hcloud EdgeSec ShowDomains --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowDomains --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_name": "value"
  }
}
```

```bash
hcloud EdgeSec ShowDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_list
    array    Details about a protected domain name.
  domain_list.create_time
    integer    Time when the domain name is created.
  domain_list.dispatch_status
    integer    - Scheduling status:
    - 1: Scheduling
    - 2: Scheduled
    - 3: Deleting
  domain_list.domain_name
    string    Domain name.
  domain_list.enterprise_project_id
    string    Enterprise project ID.
  domain_list.id
    string    Domain name ID.
  domain_list.policy_id
    string    Policy ID.
  domain_list.protect_status
    string    Protection status:
    - Protected: on
    - Not protected: off
  domain_list.update_time
    integer    Time when the domain name is updated.
  domain_used_quota
    integer    Used domain name quota.
  total
    integer    Total number of protected domain names.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_list": [
    {
      "create_time": 1715389902000,
      "description": "test",
      "dispatch_status": "dispatched",
      "domain_name": "xxx.test.com",
      "enterprise_project_id": "0",
      "id": "41671f652ef2430a9cb09c3c94bfd9ce",
      "policy_id": "41671f652ef2430a9cb09c3c94bfdfg",
      "protect_status": true,
      "update_time": 1715389902000
    }
  ],
  "domain_used_quota": 0,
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
