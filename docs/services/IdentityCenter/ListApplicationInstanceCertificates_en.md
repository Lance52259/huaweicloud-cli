# ListApplicationInstanceCertificates

This API is used to list application instance certificates. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/certificates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. Run `hcloud IdentityCenter ListApplicationInstanceCertificates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListApplicationInstanceCertificates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IdentityCenter ListApplicationInstanceCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_instance_certificates": [
    {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate text",
      "certificate_id": "cer-5c81c5ce-c16c-4a5d-8e55-f491f2239f1a",
      "expiry_date": 1767916800000,
      "issue_date": 1752048619976,
      "key_size": "3072",
      "status": "ACTIVE"
    },
    {
      "algorithm": "SHA256withRSA",
      "certificate": "certificate text",
      "certificate_id": "cer-a96ccdb1-5556-4454-a6ed-1415774d6693",
      "expiry_date": 1769558400000,
      "issue_date": 1753706674547,
      "key_size": "3072",
      "status": "INACTIVE"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
