# ListInstances

This API is used to obtain all instances of a component.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ServiceStage ListInstances/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListInstances/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ServiceStage ListInstances/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of instances.
  instances
    array    Instance list.
  instances.application_id
    string    Application ID.
  instances.application_name
    string    Application name.
  instances.artifacts
    string    -
  instances.artifacts.{*}
    object    -
  instances.artifacts.{*}.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  instances.artifacts.{*}.properties
    object    Property information.
  instances.artifacts.{*}.properties.{*}
    string    -
  instances.artifacts.{*}.storage
    string    Storage mode. Value: swr or obs.
  instances.artifacts.{*}.type
    string    Type. Value: package (VM-based deployment) or image (container-based deployment).
  instances.artifacts.{*}.url
    string    Software package or image address. For the image which is automatically generated using the component source code or software package, the format is "Component name:v${index}".
  instances.artifacts.{*}.version
    string    Version number.
  instances.component_id
    string    Component ID.
  instances.component_name
    string    Component name.
  instances.create_time
    integer    Creation time.
  instances.creator
    string    Creator.
  instances.environment_id
    string    Component environment ID.
  instances.environment_name
    string    Environment name.
  instances.external_accesses
    array    Access mode.
  instances.external_accesses.address
    string    Access address.
  instances.external_accesses.create_time
    integer    Creation time.
  instances.external_accesses.forward_port
    integer    Port for listening to an application component process.
  instances.external_accesses.id
    string    ID.
  instances.external_accesses.protocol
    string    -
  instances.external_accesses.status
    string    -
  instances.external_accesses.type
    string    -
  instances.external_accesses.update_time
    integer    Update time.
  instances.id
    string    Component instance ID.
  instances.name
    string    Component instance name.
  instances.platform_type
    string    Platform type. Value: cce or vmapp.
  instances.status_detail
    string    -
  instances.status_detail.available_replica
    integer    Number of normal instance replicas.
  instances.status_detail.enterprise_project_id
    string    Enterprise project ID.
  instances.status_detail.fail_detail
    string    -
  instances.status_detail.last_job_id
    string    Latest job ID.
  instances.status_detail.last_job_status
    string    last job status
  instances.status_detail.replica
    integer    Number of replicas.
  instances.status_detail.status
    string    -
  instances.update_time
    integer    Update time.
  instances.version
    string    Component version.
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
