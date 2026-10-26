# ListComponents

Obtain the component list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/applications/{{application_id}}/components`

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
  --limit
    optional    string    query    Maximum number of returned results.
  --offset
    optional    string    query    Pagination offset, that is, the start position for query.
  --sort
    optional    string    query    Ascending and ascending order rule.
  --sort_key
    optional    string    query    Sorting field.
  --status
    optional    string    query    Component status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE ListComponents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ListComponents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "sort": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE ListComponents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Component.
  items.[N].id
    string    Component ID.
  items.[N].name
    string    Component name.
  items.[N].annotations.{*}
    string    Resource information.
  items.[N].created_at
    string    Creation time.
  items.[N].updated_at
    string    Update time.
  items.[N].spec.runtime
    string    Language or runtime.
  items.[N].spec.env_id
    string    Environment ID.
  items.[N].spec.replica
    integer    Number of instances.
  items.[N].spec.source.code.auth_name
    string    Authorization name.
  items.[N].spec.source.code.branch
    string    Branch.
  items.[N].spec.source.code.namespace
    string    Namespace, which must be Base64-encoded.
  items.[N].spec.source.type
    string    Source type.
  items.[N].spec.source.sub_type
    string    Source subtype.
    - If type is code, sub_type indicates a code repository, such as DevCloud (CodeArts), GitLab, GitHub, Gitee, or Bitbucket.
    - If type is softwarePackage, sub_type indicates a software package repository, such as BinObs or BinDevCloud (CodeArts Release Repo).
  items.[N].spec.source.url
    string    URL.
    - If type is image, url indicates an image address.
    - If type is code, url indicates a Git address.
    - If type is softwarePackage, url indicates a software package address.
  items.[N].spec.build.archive.artifact_namespace
    string    SWR organization for product management.
  items.[N].spec.build.parameters.{*}
    string    Additional parameters. Options:
    - base_image: base image address.
    - build_cmd: custom build command.
    - dockerfile_path: custom dockerfile path.
    - dockerfile_content: custom dockerfile content.
    - artifact_name: product to be run after the Java multi-module build. The value ends with .jar.
  items.[N].spec.resource_limit.cpu_limit
    string    CPU limit.
  items.[N].spec.resource_limit.memory_limit
    string    Memory limit.
  items.[N].spec.access_info.[N].address
    string    Access address.
  items.[N].spec.access_info.[N].type
    string    Access mode type.
  items.[N].spec.image_url
    string    Image address.
  items.[N].spec.available_replica
    integer    Number of available instances.
  items.[N].spec.job_id
    string    Job ID.
  items.[N].spec.build_id
    string    Build job ID.
  items.[N].spec.status
    string    Component status.
  items.[N].spec.build_log_id
    string    Build log ID.
  items.[N].spec.configuration_operation_id
    string    Latest operation ID.
  total_count
    integer    Total number of pages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"items\": [\n    {\n      \"id\": \"610fb1de-5ac6-424e-b910-d7be902575d0\",\n      \"name\": \"demo-xxx\",\n      \"annotations\": {\n        \"version\": \"1.0.0\",\n        \"enterprise_project_id\": \"\"\n      },\n      \"created_at\": \"2022-06-09T07:01:05.323979Z\",\n      \"updated_at\": \"2022-06-09T07:01:05.323979Z\",\n      \"spec\": {\n        \"runtime\": \"Docker\",\n        \"env_id\": \"50d18173-5df0-4db4-a2b6-8a428d42146b\",\n        \"replica\": 1,\n        \"source\": {\n          \"type\": \"image\",\n          \"url\": \"xxx/demo-jar:v2\"\n        },\n        \"build\": {\n          \"archive\": {\n            \"artifact_namespace\": \"xxx\"\n          },\n          \"parameters\": {\n            \"base_image\": \"\"\n          }\n        },\n        \"resource_limit\": {\n          \"cpu_limit\": \"500m\",\n          \"memory_limit\": \"1Gi\"\n        },\n        \"image_url\": \"xxx/demo-jar:v2\",\n        \"available_replica\": 1,\n        \"job_id\": \"251b7d84-c353-416a-864f-5878a94c3d28\",\n        \"status\": \"running\",\n        \"configuration_operation_id\":\"xxx\"\n      }\n    }\n  ],\n  \"total_count\": 1\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
