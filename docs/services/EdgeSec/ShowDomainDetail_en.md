# ShowDomainDetail

This API is used to query a protected domain name.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/domains/{{domain_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Protected domain name ID.
```

## Examples

```bash
hcloud EdgeSec ShowDomainDetail --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Time when the domain name is created.
  description
    string    Domain name description.
  domain_name
    string    Domain name.
  enterprise_project_id
    string    Enterprise project ID.
  id
    string    Domain name ID.
  policy_id
    string    Policy ID.
  protect_status
    string    Protection status:
    - Protected: on
    - Not protected: off
  update_time
    integer    Time when the domain name is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "description": "string",
  "domain_name": "string",
  "enterprise_project_id": "string",
  "id": "string",
  "policy_id": "string",
  "protect_status": "string",
  "update_time": 0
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
