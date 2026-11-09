# CreateComponent

An application component implements a service feature of an application. It is in the form of code or software package and can be deployed independently. This API is used to create an application component.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cas/applications/{{application_id}}/components`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --category
    required    string    body    Application component types include Webapp, MicroService, and Common.
  --name
    required    string    body    Application component name.
  --runtime
    required    string    body    Runtime type.
  --build.parameters.artifact_namespace
    optional    string    body    Build archive organization. Default value: cas_{project_id}.
  --build.parameters.build_cmd
    optional    string    body    Compilation command. Default:1. When build.sh exists in the root directory, the command is ./build.sh.2. When build.sh does not exist in the root directory, the command varies depending on the OS. Example:Java and Tomcat: mvn clean package.Nodejs: npm build.
  --build.parameters.cluster_id
    optional    string    body    ID of the cluster to be built.
  --build.parameters.dockerfile_path
    optional    string    body    Address of the Docker file. By default, the Docker file is in the root directory (./).
  --build.parameters.node_label_selector
    optional    object    body    key indicates the key of the tag, and value indicates the value of the tag.
  --description
    optional    string    body    Description.
  --source.kind
    optional    string    body    Source type. Option: source code or artifact software package.
  --source.spec.auth
    optional    string    body    Authentication mode. Value: iam or none. Default value: iam.
  --source.spec.properties.bucket
    optional    string    body    Name of the OBS bucket where the software package is stored.
  --source.spec.properties.endpoint
    optional    string    body    Object Storage Service (OBS) endpoint address. Example: https://obs.region_name.external_domain_name.com.
  --source.spec.properties.key
    optional    string    body    Object in the OBS bucket, which is usually the name of the software package. If there is a folder, the path of the folder must be added. Example: test.jar or demo/test.jar.
  --source.spec.repo_auth
    optional    string    body    Authorization name, which can be obtained from the authorization list.
  --source.spec.repo_ref
    optional    string    body    Code branch or tag. Default value: master.
  --source.spec.repo_type
    optional    string    body    Code repository. Value: GitHub, GitLab, Gitee, or Bitbucket.
  --source.spec.repo_url
    optional    string    body    Code repository URL. Example: https://github.com/example/demo.git.
  --source.spec.storage
    optional    string    body    Storage mode. Value: swr or obs.
  --source.spec.type
    optional    string    body    Type. Value: package.
  --source.spec.url
    optional    string    body    Source code address of the software package. Example: https://{IP}:20202/xxx/xxx.jar.
  --source.spec.webUrl
    optional    string    body    Address of the software package/source code repository.
  --sub_category
    optional    string    body    Application component sub-type. Webapp sub-types include Web, Magento, and Wordpress. MicroService sub-types include Java Chassis, Go Chassis, Mesher, and SpringCloud. Common sub-type can be empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage CreateComponent/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage CreateComponent/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "build": {
      "parameters": {
        "artifact_namespace": "string",
        "build_cmd": "string",
        "cluster_id": "string",
        "dockerfile_path": "string",
        "node_label_selector": {}
      }
    },
    "category": "Webapp",
    "description": "string",
    "name": "string",
    "runtime": "Tomcat8",
    "source": {
      "kind": "code",
      "spec": {
        "auth": "string",
        "properties": {
          "bucket": "string",
          "endpoint": "string",
          "key": "string"
        },
        "repo_auth": "string",
        "repo_ref": "string",
        "repo_type": "GitHub",
        "repo_url": "string",
        "storage": "swr",
        "type": "package",
        "url": "string",
        "webUrl": "string"
      }
    },
    "sub_category": "Web"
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
hcloud ServiceStage CreateComponent/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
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
