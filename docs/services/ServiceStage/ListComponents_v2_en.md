# ListComponents

This API is used to obtain all components of an application.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --limit
    optional    integer    query    Number of records to be displayed. If this parameter is specified, pagination query is performed. The value ranges from 0 to 100. If this parameter is not specified, no pagination query is performed. A maximum of 1000 records can be displayed.
  --offset
    optional    integer    query    Offset. Default value: 0.
  --order
    optional    string    query    Descending or ascending order. Default value: desc.
  --order_by
    optional    string    query    Sorting field. By default, query results are sorted by creation time. Enumerated values supported: create_time, name, and update_time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ListComponents/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListComponents/v2 --skeleton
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
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ListComponents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of components.
  components.[N].id
    string    Component ID.
  components.[N].application_id
    string    Application ID.
  components.[N].name
    string    Application component name.
  components.[N].project_id
    string    Project ID.
  components.[N].runtime
    string    Runtime type.
  components.[N].category
    string    Application component types include Webapp, MicroService, and Common.
  components.[N].sub_category
    string    Application component sub-type. Webapp sub-types include Web, Magento, and Wordpress. MicroService sub-types include Java Chassis, Go Chassis, Mesher, and SpringCloud. Common sub-type can be empty.
  components.[N].description
    string    Component description.
  components.[N].status
    integer    Value: 0 or 1. 0: Normal. 1: Being deleted.
  components.[N].source.kind
    string    Source type. Option: source code or artifact software package.
  components.[N].source.spec.storage
    string    Storage mode. Value: swr or obs.
  components.[N].source.spec.type
    string    Type. Value: package.
  components.[N].source.spec.url
    string    Source code address of the software package. Example: https://{IP}:20202/xxx/xxx.jar.
  components.[N].source.spec.webUrl
    string    Address of the software package/source code repository.
  components.[N].source.spec.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  components.[N].source.spec.properties.endpoint
    string    Object Storage Service (OBS) endpoint address. Example: https://obs.region_name.external_domain_name.com.
  components.[N].source.spec.properties.bucket
    string    Name of the OBS bucket where the software package is stored.
  components.[N].source.spec.properties.key
    string    Object in the OBS bucket, which is usually the name of the software package. If there is a folder, the path of the folder must be added. Example: test.jar or demo/test.jar.
  components.[N].source.spec.repo_type
    string    Code repository. Value: GitHub, GitLab, Gitee, or Bitbucket.
  components.[N].source.spec.repo_url
    string    Code repository URL. Example: https://github.com/example/demo.git.
  components.[N].source.spec.repo_ref
    string    Code branch or tag. Default value: master.
  components.[N].source.spec.repo_auth
    string    Authorization name, which can be obtained from the authorization list.
  components.[N].build.id
    string    Build ID, which can be obtained from the build list.
  components.[N].build.parameters.build_cmd
    string    Compilation command. Default:1. When build.sh exists in the root directory, the command is ./build.sh.2. When build.sh does not exist in the root directory, the command varies depending on the OS. Example:Java and Tomcat: mvn clean package.Nodejs: npm build.
  components.[N].build.parameters.dockerfile_path
    string    Address of the Docker file. By default, the Docker file is in the root directory (./).
  components.[N].build.parameters.artifact_namespace
    string    Build archive organization. Default value: cas_{project_id}.
  components.[N].build.parameters.cluster_id
    string    Specifies the ID of a cluster to be built.
  components.[N].build.parameters.node_label_selector
    object    key indicates the tag key, and value indicates the tag value.
  components.[N].creator
    string    Creator.
  components.[N].create_time
    integer    Creation time.
  components.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "components": [
    {
      "category": "Webapp",
      "create_time": 1572263247157,
      "description": "desc",
      "id": "6f8a56d1-59dc-4783-8676-81e44486eeab",
      "name": "app-bypspe",
      "runtime": "Docker",
      "sub_category": "Web",
      "update_time": 1572263247157
    }
  ],
  "count": 10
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
