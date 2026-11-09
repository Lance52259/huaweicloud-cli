# StartVpcep

This API is used to enable the VPC endpoint service.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose VPC endpoint you want to enable.
  --dualstack_enable
    optional    boolean    body    Whether to enable IPv4/IPv6 dual-stack networking is only supported when creating a professional-type endpoint, and the cluster's VPC subnet must support IPv6.
    - true：Turn on.
    - false：Turn off.
  --endpoint_with_dns_name
    optional    boolean    body    Enable the VPC endpoint.
  --profession_vpcep
    optional    boolean    body    Create a professional terminal node.
    - true：Turn on.
    - false：Turn off.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS StartVpcep/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS StartVpcep/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dualstack_enable": true,
    "endpoint_with_dns_name": "true",
    "profession_vpcep": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS StartVpcep/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    Operations. The fixed value is **createVpcepservice**, indicating that the VPC endpoint is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "createVpcepservice"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
