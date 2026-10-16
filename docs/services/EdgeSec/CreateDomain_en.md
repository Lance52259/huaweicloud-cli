# CreateDomain

This API is used to create a protected domain name.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    body    Protected domain name (port allowed).
  --enterprise_project_id
    required    string    body    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --description
    optional    string    body    Domain name description.
  --policy_id
    optional    string    body    ID of the policy associated with the protected domain name.
```

## Examples

1. Run `hcloud EdgeSec CreateDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec CreateDomain --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "domain_name": "value",
    "enterprise_project_id": "value",
    "policy_id": "value"
  }
}
```

```bash
hcloud EdgeSec CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
