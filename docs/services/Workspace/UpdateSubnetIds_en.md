# UpdateSubnetIds

Modifies a site service subnet.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/sites/{{site_id}}/subnet-ids`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_id
    required    string    path    Site ID.
  --subnet_ids.[N]
    optional    array<string>    body    Service subnet ID.
  --vpc_config_infos.[N].default_access_vpc
    optional    boolean    body    Whether the default access VPC is used.
  --vpc_config_infos.[N].subnet_ids.[N]
    optional    array<string>    body    Subnet IDs
  --vpc_config_infos.[N].used_subnet_ids.[N]
    optional    array<string>    body    Information about used subnets.
  --vpc_config_infos.[N].vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. Run `hcloud Workspace UpdateSubnetIds --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSubnetIds --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "subnet_ids": [
      {}
    ],
    "vpc_config_infos": [
      {
        "default_access_vpc": true,
        "subnet_ids": [
          {}
        ],
        "used_subnet_ids": [
          {}
        ],
        "vpc_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSubnetIds --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
