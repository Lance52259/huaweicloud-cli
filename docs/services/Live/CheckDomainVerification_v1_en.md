# CheckDomainVerification

This API is used to verify the ownership of a domain name to be added.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/domain/verification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    body    Domain name.
  --verify_type
    required    string    body    Verification method. The options are **DNS** (DNS resolution verification) and **FILE** (file verification).
```

## Examples

1. Run `hcloud Live CheckDomainVerification/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CheckDomainVerification/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain": "value",
    "verify_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CheckDomainVerification/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Primary domain name.
  verify_content
    string    Verification value, which is the DNS record value or file content.
  verify_result
    boolean    Verification result. **true** indicates that the verification is successful and the ownership is confirmed. **false** indicates that the ownership is not confirmed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": "example.com",
  "verify_content": "liveauth_35437cc60f99bc14d6f51528a5496b9d96582828bd506ba74785fdea90c094b2",
  "verify_result": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
