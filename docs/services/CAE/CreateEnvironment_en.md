# CreateEnvironment

This API is used to create an environment.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Environment.
  --metadata.name
    required    string    body    Environment name.
  --metadata.annotations.{*}
    optional    string    body    Additional parameters for creating an environment.
    - vpc_id: ID of the VPC bound to the created environment.
    - group_name: name of the SWR organization bound to the created environment.
    - type: environment type, which can only be exclusive.
    - subnet_id: ID of the VPC subnet bound to the created environment.
    - security_group_id: ID of the security group bound to the environment. This parameter is optional. If it is not specified, the CAE background automatically creates a security group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateEnvironment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Environment",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"job_id\": \"xxx\" \n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
