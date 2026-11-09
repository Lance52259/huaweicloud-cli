# ExecuteAction

This API is used to perform operations (such as deploy, upgrade, restart, stop, start, scale, configure, and roll back) on a component.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/action`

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
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Action.
  --metadata.annotations.{*}
    optional    string    body    Resource information.
  --metadata.name
    optional    string    body    Action name.
  --spec.build.archive.artifact_namespace
    optional    string    body    SWR organization for product management.
  --spec.build.parameters.{*}
    optional    string    body    Additional parameters. Options:
    - base_image: base image address.
    - build_cmd: custom build command.
    - dockerfile_path: custom dockerfile path.
    - dockerfile_content: custom dockerfile content.
    - artifact_name: product to be run after the Java multi-module build. The value ends with .jar.
  --spec.replica
    optional    integer    body    Number of instances.
  --spec.resource_limit.cpu_limit
    optional    string    body    CPU limit.
  --spec.resource_limit.memory_limit
    optional    string    body    Memory limit.
  --spec.snapshot_index
    optional    integer    body    Snapshot index.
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
  --spec.source.type
    optional    string    body    Source type.
  --spec.source.url
    optional    string    body    URL.
    - If type is image, url indicates an image address.
    - If type is code, url indicates a Git address.
    - If type is softwarePackage, url indicates a software package address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE ExecuteAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ExecuteAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Action",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "deploy"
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
      "replica": 0,
      "resource_limit": {
        "cpu_limit": "500m",
        "memory_limit": "1Gi"
      },
      "snapshot_index": 0,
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
    "component_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE ExecuteAction --cli-profile=profileName --cli-jsonInput=request.json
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
"{\n  \"job_id\": \"xxx\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
