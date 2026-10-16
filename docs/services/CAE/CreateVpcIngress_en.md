# CreateVpcIngress

This API is used to create the configuration for the VPC to access the CAE environment.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/vpc-ingress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    optional    string    body    API version. Fixed value: v1.
  --items.[N].subnet_id
    optional    string    body    ID of the selected VPC subnet.
  --items.[N].vpc_id
    optional    string    body    ID of the selected VPC.
  --kind
    optional    string    body    API type. Fixed value: VpcIngress.
```

## Examples

1. Run `hcloud CAE CreateVpcIngress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateVpcIngress --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "items": [
      {
        "subnet_id": "value",
        "vpc_id": "value"
      }
    ],
    "kind": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateVpcIngress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Ingress record ID.
  job_id
    string    ID of the job for creating an ingress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"id\": \"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa\",\n  \"job_id\": \"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaab\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
