# UpdateAgencyV5

This API is used to modify a trust agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/agencies/{{agency_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Trust agency ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --description
    optional    string    body    Description of a trust agency.
  --max_session_duration
    optional    integer    body    Maximum session duration of a trust agency. The value ranges from 3,600 to 43,200. The default value is 3,600 seconds.
```

## Examples

```bash
hcloud IAM UpdateAgencyV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
