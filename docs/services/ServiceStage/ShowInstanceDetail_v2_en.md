# ShowInstanceDetail

This API is used to query instance details based on the instance ID.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}`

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
  --instance_id
    required    string    path    Component instance ID.
```

## Examples

```bash
hcloud ServiceStage ShowInstanceDetail/v2 --cli-profile=profileName --project_id=value --application_id=value --component_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Component instance ID.
  name
    string    Component instance name.
  description
    string    Instance description.
  environment_id
    string    Component environment ID.
  platform_type
    string    Platform type. Value: cce or vmapp.
  flavor_id
    string    Resource specifications.
  artifacts.{*}.storage
    string    Storage mode. Value: swr or obs.
  artifacts.{*}.type
    string    Type. Value: package (VM-based deployment) or image (container-based deployment).
  artifacts.{*}.url
    string    Software package or image address. For the image which is automatically generated using the component source code or software package, the format is "Component name:v${index}".
  artifacts.{*}.auth
    string    Authentication mode. Value: iam or none. Default value: iam.
  artifacts.{*}.version
    string    Version number.
  artifacts.{*}.properties.{*}
    string    Property information.
  version
    string    Component version.
  configuration
    object    Component configurations, such as environment variables.
  creator
    string    Creator.
  create_time
    integer    Creation time.
  update_time
    integer    Update time.
  external_accesses.[N].id
    string    ID.
  external_accesses.[N].protocol
    string    Protocol.
  external_accesses.[N].address
    string    Access address.
  external_accesses.[N].forward_port
    integer    Port for listening to an application component process.
  external_accesses.[N].type
    string    Type.
  external_accesses.[N].status
    string    Status.
  external_accesses.[N].create_time
    integer    Creation time.
  external_accesses.[N].update_time
    integer    Update time.
  refer_resources.[N].id
    string    Resource ID.
  refer_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  refer_resources.[N].refer_alias
    string    Application alias. This parameter is available only when type is set to dcs. Value: "distributed_session", "distributed_cache",or "distributed_session, distributed_cache" (default).
  refer_resources.[N].parameters
    object    Reference resource parameter.
  status_detail.status
    string    Instance status.
  status_detail.available_replica
    integer    Number of normal instance replicas.
  status_detail.replica
    integer    Number of replicas.
  status_detail.fail_detail
    string    Failure description. cluster_deleted,        // The cluster has been deleted.cluster_unavailable,    // The cluster is unavailable.cluster_inaccessible,   // The cluster cannot be accessed.namespace_deleted,      // The namespace has been deleted.namespace_unavailable,  // The namespace is unavailable.namespace_inaccessible, // The namespace cannot be accessed.resource_deleted,       // The resource has been deleted.
  status_detail.last_job_id
    string    Latest job ID.
  status_detail.last_job_status
    string    last job status
  status_detail.enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "id": "string",
  "name": "string",
  "platform_type": "cce",
  "refer_resources": [
    {
      "id": "b6862a62-d916-11e9-bdf1-0255ac101fd9",
      "parameters": {
        "namespace": "default"
      },
      "refer_alias": null,
      "type": "cce"
    },
    {
      "id": "ecbde1d8-dd03-11e9-8073-fa163e511d78",
      "parameters": {
        "capacity": "10\r",
        "class": "nfs-rw",
        "name": "cas-e063c731-f304-4c69-908c-a9c656c5d0dc-mbaas-sfs",
        "type": "sfs"
      },
      "refer_alias": null,
      "type": "pvc"
    },
    {
      "id": "b9b8f9ad-1a2e-403d-83f1-cb71a3c06df8",
      "parameters": {
        "subnet": {
          "id": "daac28df-4bb2-435d-af7c-81f0eddc3ab7",
          "name": "subnet-9002"
        }
      },
      "refer_alias": null,
      "type": "vpc"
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
