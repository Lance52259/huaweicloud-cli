# ListComponentSnapshots

Obtain the component snapshot list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/snapshots`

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
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE ListComponentSnapshots --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ListComponentSnapshots --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE ListComponentSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: ComponentSnapshot.
  items.[N].component_id
    string    Component ID.
  items.[N].index
    integer    Snapshot index.
  items.[N].context.app_id
    string    Application ID.
  items.[N].context.available_replica
    integer    Number of available instances.
  items.[N].context.build
    string    Component build information.
  items.[N].context.build_id
    string    Build job ID.
  items.[N].context.build_log_id
    string    Build log ID.
  items.[N].context.env_id
    string    Environment ID.
  items.[N].context.id
    string    Component ID.
  items.[N].context.image_url
    string    Image address.
  items.[N].context.job_id
    string    Job ID.
  items.[N].context.log_group_id
    string    ID of an LTS log group.
  items.[N].context.log_stream_id
    string    ID of an LTS log stream.
  items.[N].context.name
    string    Component name.
  items.[N].context.operation
    string    Operation performed on a component.
  items.[N].context.operation_status
    string    Status of the operation performed on a component.
  items.[N].context.replica
    integer    Number of instances.
  items.[N].context.resource_limit
    string    Component specifications.
  items.[N].context.runtime
    string    Language or runtime.
  items.[N].context.source
    string    Component source.
  items.[N].context.status
    string    Component status.
  items.[N].context.version
    string    Component version.
  items.[N].context.created_at
    string    Creation time.
  items.[N].context.updated_at
    string    Update time.
  items.[N].created_at
    string    Creation time.
  items.[N].updated_at
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentSnapshot\",\n  \"items\": [\n    {\n      \"component_id\": \"79229698-e2ec-47db-81df-599b59a9fc17\",\n      \"index\": 1,\n      \"context\": {\n        \"app_id\": \"d65fd1d7-9df8-424f-ba4d-44b1bb7cfc05\",\n        \"available_replica\": 1,\n        \"build\": \"{\\\"archive\\\":{\\\"artifact_namespace\\\":\\\"cae-test\\\"},\\\"parameters\\\":{\\\"base_image\\\":\\\"\\\"}}\",\n        \"env_id\": \"7eb2f920-e183-4d4e-9b9d-fffb875ae520\",\n        \"id\": \"79229698-e2ec-47db-81df-599b59a9fc17\",\n        \"image_url\": \"nginx:stable-alpine-perl\",\n        \"job_id\": \"4681ac3f-5771-4d98-97ad-9e25171b26b8\",\n        \"log_group_id\": \"96fe4c34-578a-4ea8-8e77-ee59bf8a0fd1\",\n        \"log_stream_id\": \"9c024ad2-5c80-45ee-8651-5f2bd89d3c7e\",\n        \"name\": \"test\",\n        \"operation\": \"deploy\",\n        \"operation_status\": \"started\",\n        \"replica\": 1,\n        \"resource_limit\": \"{\\\"cpu_limit\\\":\\\"500m\\\",\\\"memory_limit\\\":\\\"1Gi\\\"}\",\n        \"runtime\": \"Docker\",\n        \"source\": \"{\\\"type\\\":\\\"image\\\",\\\"url\\\":\\\"nginx:stable-alpine-perl\\\"}\",\n        \"status\": \"running\",\n        \"version\": \"1.0.0\",\n        \"created_at\": \"2023-02-27T06:22:46.812877Z\",\n        \"updated_at\": \"2023-02-27T06:22:46.812877Z\"\n      },\n      \"created_at\": \"2023-02-27T08:26:39.362226Z\",\n      \"updated_at\": \"2023-02-27T08:26:39.362226Z\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
