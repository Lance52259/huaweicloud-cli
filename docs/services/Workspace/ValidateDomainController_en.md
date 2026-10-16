# ValidateDomainController

Verifies domain management.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/domain-controllers/validation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dc_ip
    required    string    body    IP address of the domain controller.
  --dc_name
    required    string    body    Name of the domain controller.
  --domain
    required    string    body    Domain name.
  --domain_admin_account
    optional    string    body    Domain administrator account.
  --domain_password
    optional    string    body    Domain administrator account and password.
  --is_ldaps_enable
    optional    boolean    body    Whether to enable LDAPS.
  --ldaps_certificate
    optional    string    body    Key certificate used by LDAPS.
```

## Examples

1. Run `hcloud Workspace ValidateDomainController --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ValidateDomainController --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dc_ip": "value",
    "dc_name": "value",
    "domain": "value",
    "domain_admin_account": "value",
    "domain_password": "value",
    "is_ldaps_enable": true,
    "ldaps_certificate": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ValidateDomainController --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
