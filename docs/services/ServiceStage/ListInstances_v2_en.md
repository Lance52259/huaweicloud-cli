# ListInstances

This API is used to obtain all instances of a component.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances`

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

Run `hcloud ServiceStage ListInstances/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListInstances/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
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
hcloud ServiceStage ListInstances/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of instances.
  instances.[N].id
    string    Component instance ID.
  instances.[N].application_id
    string    Application ID.
  instances.[N].application_name
    string    Application name.
  instances.[N].component_id
    string    Component ID.
  instances.[N].component_name
    string    Component name.
  instances.[N].name
    string    Component instance name.
  instances.[N].environment_id
    string    Component environment ID.
  instances.[N].environment_name
    string    Environment name.
  instances.[N].platform_type
    string    Platform type. Value: cce or vmapp.
  instances.[N].version
    string    Component version.
  instances.[N].external_accesses.[N].id
    string    ID.
  instances.[N].external_accesses.[N].protocol
    string    Protocol.
  instances.[N].external_accesses.[N].address
    string    Access address.
  instances.[N].external_accesses.[N].forward_port
    integer    Port for listening to an application component process.
  instances.[N].external_accesses.[N].type
    string    Type.
  instances.[N].external_accesses.[N].status
    string    Status.
  instances.[N].external_accesses.[N].create_time
    integer    Creation time.
  instances.[N].external_accesses.[N].update_time
    integer    Update time.
  instances.[N].artifacts.{*}.storage
    string    Storage mode. Value: swr or obs.
  instances.[N].artifacts.{*}.type
    string    Type. Value: package (VM-based deployment) or image (container-based deployment).
  instances.[N].artifacts.{*}.url
    string    Software package or image address. For the image which is automatically generated using the component source code or software package, the format is "Component name:v${index}".
  instances.[N].artifacts.{*}.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  instances.[N].artifacts.{*}.version
    string    Version number.
  instances.[N].artifacts.{*}.properties.{*}
    string    Property information.
  instances.[N].creator
    string    Creator.
  instances.[N].create_time
    integer    Creation time.
  instances.[N].update_time
    integer    Update time.
  instances.[N].status_detail.status
    string    Instance status.
  instances.[N].status_detail.available_replica
    integer    Number of normal instance replicas.
  instances.[N].status_detail.replica
    integer    Number of replicas.
  instances.[N].status_detail.fail_detail
    string    Failure description. cluster_deleted,        // The cluster has been deleted.cluster_unavailable,    // The cluster is unavailable.cluster_inaccessible,   // The cluster cannot be accessed.namespace_deleted,      // The namespace has been deleted.namespace_unavailable,  // The namespace is unavailable.namespace_inaccessible, // The namespace cannot be accessed.resource_deleted,       // The resource has been deleted.
  instances.[N].status_detail.last_job_id
    string    Latest job ID.
  instances.[N].status_detail.last_job_status
    string    last job status
  instances.[N].status_detail.enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "instances": [
    {
      "application_id": "string",
      "application_name": "string",
      "artifacts": {
        "container-name": {
          "auth": "iam",
          "storage": "swr",
          "type": "image",
          "url": "100.125.0.198:20202/adminuser/junit-platformstest:1.0"
        }
      },
      "component_id": "string",
      "component_name": "string",
      "create_time": 0,
      "creator": "string",
      "environment_id": "string",
      "environment_name": "string",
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
      "id": "string",
      "name": "string",
      "platform_type": "string",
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
  ]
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
