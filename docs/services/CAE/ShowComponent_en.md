# ShowComponent

Obtain the details of a component.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}`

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

Run `hcloud CAE ShowComponent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ShowComponent --skeleton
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
hcloud CAE ShowComponent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Component.
  metadata.id
    string    Component ID.
  metadata.name
    string    Component name.
  metadata.annotations.{*}
    string    Additional attributes of the component. Options:
    - log_group_id: ID of an LTS log group.
    - log_stream_id: ID of an LTS log stream.
    - version: component version.
  metadata.created_at
    string    Creation time.
  metadata.updated_at
    string    Update time.
  spec.runtime
    string    Language or runtime.
  spec.env_id
    string    Environment ID.
  spec.replica
    integer    Number of instances.
  spec.source.code.auth_name
    string    Authorization name.
  spec.source.code.branch
    string    Branch.
  spec.source.code.namespace
    string    Namespace, which must be Base64-encoded.
  spec.source.type
    string    Source type.
  spec.source.sub_type
    string    Source subtype.
    - If type is code, sub_type indicates a code repository, such as DevCloud (CodeArts), GitLab, GitHub, Gitee, or Bitbucket.
    - If type is softwarePackage, sub_type indicates a software package repository, such as BinObs or BinDevCloud (CodeArts Release Repo).
  spec.source.url
    string    URL.
    - If type is image, url indicates an image address.
    - If type is code, url indicates a Git address.
    - If type is softwarePackage, url indicates a software package address.
  spec.build.archive.artifact_namespace
    string    SWR organization for product management.
  spec.build.parameters.{*}
    string    Additional parameters. Options:
    - base_image: base image address.
    - build_cmd: custom build command.
    - dockerfile_path: custom dockerfile path.
    - dockerfile_content: custom dockerfile content.
    - artifact_name: product to be run after the Java multi-module build. The value ends with .jar.
  spec.resource_limit.cpu_limit
    string    CPU limit.
  spec.resource_limit.memory_limit
    string    Memory limit.
  spec.access_info.[N].address
    string    Access address.
  spec.access_info.[N].type
    string    Access mode type.
  spec.image_url
    string    Image address.
  spec.available_replica
    integer    Number of available instances.
  spec.job_id
    string    Job ID.
  spec.build_id
    string    Build job ID.
  spec.status
    string    Component status.
  spec.build_log_id
    string    Build log ID.
  spec.configuration_operation_id
    string    Latest operation ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"metadata\": {\n    \"id\": \"b04980af-5f20-49ec-b499-79b5a4eb8a43\",\n    \"name\": \"test\",\n    \"annotations\": {\n      \"log_group_id\": \"96fe4c34-578a-4ea8-8e77-ee59bf8a0fd1\",\n      \"log_stream_id\": \"9c024ad2-5c80-45ee-8651-5f2bd89d3c7e\",\n      \"version\": \"1.0.0\"\n    },\n    \"created_at\": \"2023-03-03T03:32:10.040303Z\",\n    \"updated_at\": \"2023-03-03T03:32:10.040303Z\"\n  },\n  \"spec\": {\n    \"runtime\": \"Docker\",\n    \"env_id\": \"7eb2f920-e183-4d4e-9b9d-fffb875ae520\",\n    \"replica\": 1,\n    \"source\": {\n      \"type\": \"image\",\n      \"url\": \"nginx:stable-alpine-perl\"\n    },\n    \"resource_limit\": {\n      \"cpu_limit\": \"500m\",\n      \"memory_limit\": \"1Gi\"\n    },\n    \"image_url\": \"nginx:stable-alpine-perl\",\n    \"available_replica\": 1,\n    \"job_id\": \"c96c6907-5c69-4d72-bce0-03926a857b21\",\n    \"status\": \"running\"\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
