# CreateVpcEndpoint

This API is used to create a VPC endpoint.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/vpc-endpoint`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph CreateVpcEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateVpcEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
