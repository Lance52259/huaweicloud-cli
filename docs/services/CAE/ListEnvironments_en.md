# ListEnvironments

Obtain the environment list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/environments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
```

## Examples

```bash
hcloud CAE ListEnvironments --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Environment.
  items.[N].id
    string    Environment ID.
  items.[N].name
    string    Environment name.
  items.[N].job_id
    string    Job ID.
  items.[N].status
    string    Environment status.
  items.[N].annotations.{*}
    string    Additional attributes of the environment.
    - cluster_id: CCE cluster ID.
    - enterprise_project_id: enterprise project ID.
    - env_category: environment category. Currently, v1 and v2 are supported. When cloud storage is authorized, v1 and v2 are different.
    - group_name: name of the SWR organization bound to the active environment.
    - inbound_eip_addr: EIP bound to the load balancer.
    - namespace: CCE cluster namespace.
    - public_elb_id: ID of the load balancer bound to the active environment.
    - type: environment type, which can only be exclusive.
    - vpc_id: ID of the VPC bound to the active environment.
  items.[N].created_at
    string    Creation time.
  items.[N].updated_at
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Environment\",\n  \"items\": [\n    {\n      \"id\": \"5d3d1e90-2f5d-4ef1-958b-3fc1ed0b0898\",\n      \"name\": \"test\",\n      \"version\": \"1.2.0\",\n      \"job_id\": \"15cbf4ff-e6a8-4504-a5e0-574b9c21493a\",\n      \"status\": \"finish\",\n      \"annotations\": {\n        \"cluster_id\": \"2177808d-a78e-11ed-be73-0255ac100b0a\",\n        \"enterprise_project_id\": \"0\",\n        \"env_category\": \"v2\",\n        \"group_name\": \"xxx\",\n        \"inbound_eip_addr\": \"100.xx.xx.xxx\",\n        \"namespace\": \"79c4xxxf5f3a4xxxda92601xxx64b1e8c-test\",\n        \"public_elb_id\": \"da9e107e-bd25-412f-9546-563ed11ae34c\",\n        \"type\": \"exclusive\",\n        \"vpc_id\": \"09902850-9454-4715-9764-018f0c3701fd\"\n      },\n      \"created_at\": \"2023-02-08T08:49:34.000737Z\",\n      \"updated_at\": \"2023-02-08T08:49:34.000737Z\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
