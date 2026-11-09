# ListComponentOverviews

This API is used to obtain all components of an application.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/overviews`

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

Run `hcloud ServiceStage ListComponentOverviews/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListComponentOverviews/v2 --skeleton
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
hcloud ServiceStage ListComponentOverviews/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Component number
  components.[N].id
    string    Application component id.
  components.[N].application_id
    string    Application id.
  components.[N].name
    string    Application component name.
  components.[N].project_id
    string    Project id.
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
    integer    Create time.
  components.[N].update_time
    integer    Update time.
  components.[N].instances.[N].instance_id
    string    Component instance id.
  components.[N].instances.[N].instance_name
    string    Component instance name.
  components.[N].instances.[N].description
    string    Component description.
  components.[N].instances.[N].environment_id
    string    Component environment ID.
  components.[N].instances.[N].platform_type
    string    Platform type. Value: cce or vmapp.
  components.[N].instances.[N].flavor_id
    string    Resource specifications.
  components.[N].instances.[N].artifacts.{*}.storage
    string    Storage mode. Value: swr or obs.
  components.[N].instances.[N].artifacts.{*}.type
    string    Type. Value: package (VM-based deployment) or image (container-based deployment).
  components.[N].instances.[N].artifacts.{*}.url
    string    Software package or image address. For the image which is automatically generated using the component source code or software package, the format is "Component name:v${index}".
  components.[N].instances.[N].artifacts.{*}.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  components.[N].instances.[N].artifacts.{*}.version
    string    Version number.
  components.[N].instances.[N].artifacts.{*}.properties.{*}
    string    Property information.
  components.[N].instances.[N].version
    string    Version number.
  components.[N].instances.[N].configuration
    object    Component configurations, such as environment variables.
  components.[N].instances.[N].creator
    string    Creator.
  components.[N].instances.[N].create_time
    integer    Create time.
  components.[N].instances.[N].update_time
    integer    Update time.
  components.[N].instances.[N].external_accesses.[N].id
    string    ID.
  components.[N].instances.[N].external_accesses.[N].protocol
    string    Protocol.
  components.[N].instances.[N].external_accesses.[N].address
    string    Access address.
  components.[N].instances.[N].external_accesses.[N].forward_port
    integer    Port for listening to an application component process.
  components.[N].instances.[N].external_accesses.[N].type
    string    Type.
  components.[N].instances.[N].external_accesses.[N].status
    string    Status.
  components.[N].instances.[N].external_accesses.[N].create_time
    integer    Creation time.
  components.[N].instances.[N].external_accesses.[N].update_time
    integer    Update time.
  components.[N].instances.[N].refer_resources.[N].id
    string    Resource ID.
  components.[N].instances.[N].refer_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  components.[N].instances.[N].refer_resources.[N].refer_alias
    string    Application alias. This parameter is available only when type is set to dcs. Value: "distributed_session", "distributed_cache",or "distributed_session, distributed_cache" (default).
  components.[N].instances.[N].refer_resources.[N].parameters
    object    Reference resource parameter.
  components.[N].instances.[N].status_detail.status
    string    Instance status.
  components.[N].instances.[N].status_detail.available_replica
    integer    Number of normal instance replicas.
  components.[N].instances.[N].status_detail.replica
    integer    Number of replicas.
  components.[N].instances.[N].status_detail.fail_detail
    string    Failure description. cluster_deleted,        // The cluster has been deleted.cluster_unavailable,    // The cluster is unavailable.cluster_inaccessible,   // The cluster cannot be accessed.namespace_deleted,      // The namespace has been deleted.namespace_unavailable,  // The namespace is unavailable.namespace_inaccessible, // The namespace cannot be accessed.resource_deleted,       // The resource has been deleted.
  components.[N].instances.[N].status_detail.last_job_id
    string    Latest job ID.
  components.[N].instances.[N].status_detail.last_job_status
    string    last job status
  components.[N].instances.[N].status_detail.enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "components": [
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
      "instances": [
        {
          "artifacts": {
            "container-name": {
              "auth": "iam",
              "storage": "swr",
              "type": "image",
              "url": "100.125.0.198:20202/adminuser/junit-platformstest:1.0"
            }
          },
          "configuration": {},
          "create_time": 0,
          "creator": "string",
          "description": "string",
          "environment_id": "string",
          "external_accesses": [
            {
              "address": "string",
              "create_time": 1571626146765,
              "forward_port": 80,
              "id": "xxx",
              "protocol": "HTTP",
              "status": "NORMAL",
              "type": "AUTO_GENERATED",
              "update_time": "1571626146765\r"
            }
          ],
          "flavor_id": "MICRO-5G:0.5C:1G",
          "instance_id": "string",
          "instance_name": "string",
          "platform_type": "cce",
          "refer_resources": [
            {
              "id": "string",
              "parameters": {},
              "refer_alias": "string",
              "type": "security_group"
            }
          ],
          "status_detail": {
            "available_replica": 1,
            "enterprise_project_id": "0",
            "fail_detail": "cluster_deleted",
            "last_job_id": "xxx",
            "last_job_status": "SUCCEEDED",
            "replica": 1,
            "status": "RUNNING"
          },
          "update_time": 0,
          "version": "string"
        }
      ],
      "name": "string",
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
