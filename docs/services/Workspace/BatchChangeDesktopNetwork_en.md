# BatchChangeDesktopNetwork

Switches desktop VPCs, subnets, IP addresses, and security groups in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/networks/batch-change`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop IDs. The value ranges from 1 to 100.
  --security_group_ids.[N]
    optional    array<string>    body    Security group IDs.
  --subnet_id
    optional    string    body    ID of the subnet to be switched. Optional. This parameter is mandatory if the network needs to be modified.
  --vpc_id
    optional    string    body    ID of the VPC to be switched. Optional. This parameter is mandatory if the network needs to be modified.
```

## Examples

1. Run `hcloud Workspace BatchChangeDesktopNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchChangeDesktopNetwork --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "security_group_ids": [
      {}
    ],
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchChangeDesktopNetwork --cli-profile=profileName --cli-jsonInput=request.json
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
