# ShowComponentDetail

This API is used to obtain application component information based on the component ID.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
```

## Examples

```bash
hcloud ServiceStage ShowComponentDetail/v2 --cli-profile=profileName --project_id=value --application_id=value --component_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application component ID.
  name
    string    Application component name.
  status
    integer    Value: 0 or 1. 0: Normal. 1: Being deleted.
  runtime
    string    Runtime type.
  category
    string    Application component types include Webapp, MicroService, and Common.
  sub_category
    string    Application component sub-type. Webapp sub-types include Web, Magento, and Wordpress. MicroService sub-types include Java Chassis, Go Chassis, Mesher, and SpringCloud. Common sub-type can be empty.
  description
    string    Description.
  project_id
    string    Project ID.
  application_id
    string    Application ID.
  source.kind
    string    Source type. Option: source code or artifact software package.
  source.spec.storage
    string    Storage mode. Value: swr or obs.
  source.spec.type
    string    Type. Value: package.
  source.spec.url
    string    Source code address of the software package. Example: https://{IP}:20202/xxx/xxx.jar.
  source.spec.webUrl
    string    Address of the software package/source code repository.
  source.spec.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  source.spec.properties.endpoint
    string    Object Storage Service (OBS) endpoint address. Example: https://obs.region_name.external_domain_name.com.
  source.spec.properties.bucket
    string    Name of the OBS bucket where the software package is stored.
  source.spec.properties.key
    string    Object in the OBS bucket, which is usually the name of the software package. If there is a folder, the path of the folder must be added. Example: test.jar or demo/test.jar.
  source.spec.repo_type
    string    Code repository. Value: GitHub, GitLab, Gitee, or Bitbucket.
  source.spec.repo_url
    string    Code repository URL. Example: https://github.com/example/demo.git.
  source.spec.repo_ref
    string    Code branch or tag. Default value: master.
  source.spec.repo_auth
    string    Authorization name, which can be obtained from the authorization list.
  build.id
    string    Build ID, which can be obtained from the build list.
  build.parameters.build_cmd
    string    Compilation command. Default:1. When build.sh exists in the root directory, the command is ./build.sh.2. When build.sh does not exist in the root directory, the command varies depending on the OS. Example:Java and Tomcat: mvn clean package.Nodejs: npm build.
  build.parameters.dockerfile_path
    string    Address of the Docker file. By default, the Docker file is in the root directory (./).
  build.parameters.artifact_namespace
    string    Build archive organization. Default value: cas_{project_id}.
  build.parameters.cluster_id
    string    Specifies the ID of a cluster to be built.
  build.parameters.node_label_selector
    object    key indicates the tag key, and value indicates the tag value.
  pipeline_ids.[N]
    array<string>    Pipeline ID list. A maximum of 10 pipeline IDs are supported.
  create_time
    integer    Creation time.
  update_time
    integer    Update time.
  creator
    string    Creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "string",
  "build": {
    "id": "string",
    "parameters": {
      "artifact_namespace": "string",
      "build_cmd": "string",
      "cluster_id": "string",
      "dockerfile_path": "string",
      "node_label_selector": {}
    }
  },
  "category": "Webapp",
  "create_time": 0,
  "creator": "string",
  "description": "string",
  "id": "string",
  "name": "string",
  "pipeline_ids": [
    "string"
  ],
  "project_id": "string",
  "runtime": "Tomcat8",
  "source": {
    "kind": "artifact",
    "spec": {
      "auth": "iam",
      "storage": "swr",
      "type": "pacakge",
      "url": "https://100.125.0.198:20202/xxx/xxx.jar"
    }
  },
  "status": 0,
  "sub_category": "Web",
  "update_time": 0
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
