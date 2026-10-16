# CreateVpcEndpoint

Create a VPC endpoint.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/host-management/vpc-endpointes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID list.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --vpc_list.[N].subnet_id_list.[N]
    optional    array<string>    body    Subnet ID.
  --vpc_list.[N].vpc_id
    optional    string    body    **Definition**
    VPC ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS CreateVpcEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateVpcEndpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "vpc_list": [
      {
        "subnet_id_list": [
          {}
        ],
        "vpc_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
