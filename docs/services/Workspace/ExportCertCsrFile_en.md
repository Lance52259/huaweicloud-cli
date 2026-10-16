# ExportCertCsrFile

Exports a Certificate Signing Request (CSR) of a CA certificate.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/certmanager/private-certificate-authorities/csr`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --distinguished_name.common_name
    required    string    body    CA name.
  --distinguished_name.country
    required    string    body    Country or region.
  --distinguished_name.locality
    required    string    body    City.
  --distinguished_name.organization
    required    string    body    Company name.
  --distinguished_name.organizational_unit
    required    string    body    Department name.
  --distinguished_name.state
    required    string    body    Province or state.
  --key_algorithm
    required    string    body    RSA algorithm for generating key pairs, either **RSA-2048** or **RSA-3072**.
  --transaction_id
    optional    string    body    Transaction ID.
```

## Examples

1. Run `hcloud Workspace ExportCertCsrFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportCertCsrFile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "distinguished_name": {
      "common_name": "value",
      "country": "value",
      "locality": "value",
      "organization": "value",
      "organizational_unit": "value",
      "state": "value"
    },
    "key_algorithm": "value",
    "transaction_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportCertCsrFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
