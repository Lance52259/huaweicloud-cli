# ExecuteAction

This API is used to perform operations (such as deploy, upgrade, restart, stop, start, scale, configure, and roll back) on a component.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/action`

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

1. Run `hcloud CAE ExecuteAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ExecuteAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "value"
    },
    "spec": {
      "build": {
        "archive": {
          "artifact_namespace": "value"
        },
        "parameters": {
          "{*}": "value"
        }
      },
      "replica": 1,
      "resource_limit": {
        "cpu_limit": "value",
        "memory_limit": "value"
      },
      "snapshot_index": 1,
      "source": {
        "code": {
          "auth_name": "value",
          "branch": "value",
          "namespace": "value"
        },
        "sub_type": "value",
        "type": "value",
        "url": "value"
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

```bash
hcloud CAE ExecuteAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
