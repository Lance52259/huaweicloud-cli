# AddSite

API for adding site information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sites`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_configs.[N].access_config.access_mode
    required    string    body    Access mode.
    - **INTERNET**: access through the Internet
    - **DEDICATED**: access through Direct Connect
    - **BOTH**: both access modes supported
  --site_configs.[N].access_config.dedicated_cidrs
    optional    string    body    CIDR blocks in Direct Connect network access. Multiple CIDR blocks are separated by semicolons (;). A maximum of 5 CIDR blocks are allowed.
  --site_configs.[N].availability_zone
    optional    string    body    AZ used for subscribing to service resources.
  --site_configs.[N].network_config.subnet_ids.[N]
    optional    array<string>    body    Network ID of the specified service subnet.
  --site_configs.[N].network_config.vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. Run `hcloud Workspace AddSite --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddSite --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "site_configs": [
      {
        "access_config": {
          "access_mode": "value",
          "dedicated_cidrs": "value"
        },
        "availability_zone": "value",
        "network_config": {
          "subnet_ids": [
            {}
          ],
          "vpc_id": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddSite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for initializing a site.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "040504q59-3527-4bw4-955b-c586fw22e11q633"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
