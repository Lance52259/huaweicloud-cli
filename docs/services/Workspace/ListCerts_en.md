# ListCerts

Lists CA certificates.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/certmanager/private-certificate-authorities`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
```

## Examples

```bash
hcloud Workspace ListCerts --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cert_list.[N].tenant_id
    string    Tenant ID.
  cert_list.[N].cert_id
    string    Certificate ID.
  cert_list.[N].common_name
    string    Certificate name.
  cert_list.[N].type
    string    Certificate type, either **ROOT** or **SUBORDINATE**.
  cert_list.[N].status
    string    Certificate status, which can be **DISABLE**, **ENABLE**, **EXPIRED**, or **DELETE**.
  cert_list.[N].key_algorithm
    string    RSA algorithm for generating keys, either **RSA-2048** or **RSA-3072**.
  cert_list.[N].signature_algorithm
    string    Signature hash algorithm.
  cert_list.[N].apply
    string    Application scenario.
  cert_list.[N].not_before
    string    Effective time.
  cert_list.[N].not_after
    string    Expiration time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cert_list": [
    {
      "apply": "Application scenario.",
      "cert_id": "f8bc69a2c3284a19ad647df12741f09c",
      "common_name": "api_test",
      "key_algorithm": "RSA-2048",
      "not_after": "2025-08-01 00:00:00",
      "not_before": "2024-08-01 00:00:00",
      "signature_algorithm": "SHA-256",
      "status": "ENABLE",
      "tenant_id": "0e1bf150b98090672f86c0054d25ce9b",
      "type": "ROOT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
