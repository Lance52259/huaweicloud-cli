# CheckAgency

This API is used to query the proxy of a dedicated engine.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WAF CheckAgency --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Proxy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Proxy name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  version
    string    **Definition**
    Version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  duration
    string    **Definition**
    Time period when the proxy exists.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  domain_id
    string    **Definition**
    Domain ID of the proxy.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  is_valid
    boolean    **Definition**
    Whether the proxy is valid.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "e3260caea68b45cab04e6f69f81a2e7c",
  "duration": "FOREVER",
  "id": "74f66b21ede043a5a25bda206f9056fc",
  "is_valid": true,
  "name": "premium_waf_svc_trust",
  "version": "V2"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
