# CreateComponent

This API is used to create a component.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/applications/{{application_id}}/components`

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
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Component.
  --metadata.annotations.{*}
    required    string    body    Additional parameter for creating a component. Only version is supported. This parameter is mandatory.
  --metadata.name
    required    string    body    Component name.
  --spec.replica
    required    integer    body    Number of instances.
  --spec.resource_limit.cpu_limit
    required    string    body    CPU limit.
  --spec.resource_limit.memory_limit
    required    string    body    Memory limit.
  --spec.runtime
    required    string    body    Language or runtime.
  --spec.source.type
    required    string    body    Source type.
  --spec.source.url
    required    string    body    URL.
    - If type is image, url indicates an image address.
    - If type is code, url indicates a Git address.
    - If type is softwarePackage, url indicates a software package address.
  --spec.build.archive.artifact_namespace
    optional    string    body    SWR organization for product management.
  --spec.build.parameters.{*}
    optional    string    body    Additional parameters. Options:
    - base_image: base image address.
    - build_cmd: custom build command.
    - dockerfile_path: custom dockerfile path.
    - dockerfile_content: custom dockerfile content.
    - artifact_name: product to be run after the Java multi-module build. The value ends with .jar.
  --spec.image_url
    optional    string    body    Image address.
  --spec.source.code.auth_name
    optional    string    body    Authorization name.
  --spec.source.code.branch
    optional    string    body    Branch.
  --spec.source.code.namespace
    optional    string    body    Namespace, which must be Base64-encoded.
  --spec.source.sub_type
    optional    string    body    Source subtype.
    - If type is code, sub_type indicates a code repository, such as DevCloud (CodeArts), GitLab, GitHub, Gitee, or Bitbucket.
    - If type is softwarePackage, sub_type indicates a software package repository, such as BinObs or BinDevCloud (CodeArts Release Repo).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateComponent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateComponent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Component",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "string"
    },
    "spec": {
      "build": {
        "archive": {
          "artifact_namespace": "string"
        },
        "parameters": {
          "{*}": "value"
        }
      },
      "image_url": "string",
      "replica": 0,
      "resource_limit": {
        "cpu_limit": "500m",
        "memory_limit": "1Gi"
      },
      "runtime": "Docker",
      "source": {
        "code": {
          "auth_name": "string",
          "branch": "string",
          "namespace": "string"
        },
        "sub_type": "BinObs",
        "type": "image",
        "url": "string"
      }
    }
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateComponent --cli-profile=profileName --cli-jsonInput=request.json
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
  spec.available_replica
    integer    Number of available instances.
  spec.status
    string    Component status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"metadata\": {\n    \"id\": \"cac09548-047f-46c4-abbd-a6a652305565\",\n    \"name\": \"test-code\",\n    \"annotations\": {\n      \"log_group_id\": \"5b13213a-84f8-4b72-8ca5-530e15cc1402\",\n      \"log_stream_id\": \"6ddf6c71-4767-46db-98a2-fe5fb301b366\",\n      \"version\": \"1.0.0\"\n    },\n    \"created_at\": \"2023-02-13T02:38:22.689607114Z\",\n    \"updated_at\": \"2023-02-13T02:38:22.689607114Z\"\n  },\n  \"spec\": {\n    \"runtime\": \"Java8\",\n    \"env_id\": \"9819b3f5-dd08-44ff-ba88-eb38e435594c\",\n    \"replica\": 1,\n    \"source\": {\n      \"type\": \"code\",\n      \"sub_type\": \"GitLab\",\n      \"url\": \"http://xxx@cpe.gitlab.com:8090/xxx/cae-backend.git\",\n      \"code\": {\n        \"branch\": \"master\",\n        \"auth_name\": \"gitlab-xxx\",\n        \"namespace\": \"em1n\"\n      }\n    },\n    \"build\": {\n      \"archive\": {\n        \"artifact_namespace\": \"xxx\"\n      },\n      \"parameters\": {\n        \"base_image\": \"openjdk:8u181-jdk-alpine\"\n        \"dockerfile_path\": \"./Dockerfile\"\n      }\n    },\n    \"resource_limit\": {\n      \"cpu_limit\": \"500m\",\n      \"memory_limit\": \"1Gi\"\n    },\n    \"available_replica\": 0,\n    \"status\": \"created\"\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
