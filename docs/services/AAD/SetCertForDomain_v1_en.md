# SetCertForDomain

Creating Or Updating Certificate For Domain

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aad/external/domains/certificate`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cert_name
    required    string    body    cert name
  --domain_id
    required    string    body    domain id
  --op_type
    required    integer    body    option type. 0 - upload, 1 - update
  --cert_file
    optional    string    body    cert file
  --cert_key_file
    optional    string    body    cert key file
```

## Examples

1. Run `hcloud AAD SetCertForDomain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD SetCertForDomain/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cert_file": "value",
    "cert_key_file": "value",
    "cert_name": "value",
    "domain_id": "value",
    "op_type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AAD SetCertForDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
