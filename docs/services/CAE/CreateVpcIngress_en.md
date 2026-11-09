# CreateVpcIngress

This API is used to create the configuration for the VPC to access the CAE environment.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/vpc-ingress`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateVpcIngress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateVpcIngress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "items": [
      {
        "subnet_id": "string",
        "vpc_id": "string"
      }
    ],
    "kind": "VpcIngress"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateVpcIngress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
