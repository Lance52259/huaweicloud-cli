# UpdateAccessMode

Changes the site access mode.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/sites/{{site_id}}/access-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_id
    required    string    path    Site ID.
  --access_mode
    optional    string    body    Access mode.
    - **INTERNET**: access through Internet
    - DEDICATED: access through Direct Connect
    - **BOTH**: both access modes supported
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --dedicated_cidrs
    optional    string    body    CIDR blocks in Direct Connect network access. Multiple CIDR blocks are separated by semicolons (;). A maximum of 5 CIDR blocks are allowed.
```

## Examples

1. Run `hcloud Workspace UpdateAccessMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_mode": "value",
    "apply_shared_vpc_dedicated_param": {
      "address": "value",
      "availability_zone": [
        {}
      ],
      "port": 1
    },
    "dedicated_cidrs": "value"
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "040504728-3697-4b7f-9af2b-c586fa2eq5c1633"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
