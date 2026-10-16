# CreateVpcEndpoint

This API is used to create a VPC endpoint.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/vpc-endpoint`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet_id
    required    string    body    ID of the subnet to connect to the endpoint.
  --vpc_id
    required    string    body    ID of the VPC to connect to the endpoint.
  --flavor
    optional    string    body    Endpoint specifications. By default, large specifications are used.
  --xrole
    optional    string    body    Agency used to create the endpoint.
```

## Examples

1. Run `hcloud FunctionGraph CreateVpcEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateVpcEndpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "flavor": "value",
    "subnet_id": "value",
    "vpc_id": "value",
    "xrole": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  endpoints.[N]
    array<string>    IP address list
  address
    string    domain address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "address": "https://xx",
  "endpoints": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
