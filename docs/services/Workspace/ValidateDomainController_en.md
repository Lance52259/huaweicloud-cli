# ValidateDomainController

Verifies domain management.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/domain-controllers/validation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ValidateDomainController --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ValidateDomainController --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dc_ip": "string",
    "dc_name": "string",
    "domain": "string",
    "domain_admin_account": "string",
    "domain_password": "string",
    "is_ldaps_enable": true,
    "ldaps_certificate": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ValidateDomainController --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
