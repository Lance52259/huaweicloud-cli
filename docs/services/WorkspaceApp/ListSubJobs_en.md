# ListSubJobs

Queries the execution status of an asynchronous subtask. If **sub_job_ids** is not empty, **offset** and **limit** do not take effect.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-sub-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_type
    required    string    query    Job type. Options:
    **CREATE_SERVER**
    **DELETE_SERVER**
    **REJOIN_DOMAIN**: Rejoining the domain on the server.
    **CHANGE_SERVER_IMAGE**
    **REINSTALL_OS**: Reinstalling the server OS.
    **MIGRATE_SERVER**
    **UPDATE_SERVER_TSVI**: Updating the virtual IP configuration.
    **UPGRADE_ACCESS_AGENT**: HDA upgrade
    **SCHEDULED_TASK**
    **UPDATE_FREEZE_STATUS**: Updating server freezing status.
  --job_id
    optional    string    query    Job ID.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --status
    optional    string    query    Job status. Options:
    **WAITING**
    **RUNNING**
    **SUCCESS**
    **FAILED**
    **ABNORMAL**
    **ROLLBACK**
    **ABORTING**: cancel.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListSubJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListSubJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Subtask ID.
  items.[N].job_type
    string    Task type:
    **CREATE_SERVER**: creating a server
    **DELETE_SERVER**: deleting a server
    **UPDATE_FREEZE_STATUS**: changing the server freezing status
    **CREATE_SERVER_IMAGE**: creating an image
    **REINSTALL_OS**: reinstalling the OS
    **CHANGE_SERVER_IMAGE**: replacing an image
    **REJOIN_DOMAIN**: rejoining the domain
    **MIGRATE_SERVER**: migrating a server
    **UPGRADE_ACCESS_AGENT**: upgrading the HDA
    **UPDATE_SERVER_TSVI**: updating a virtual session IP
    **SCHEDULED_TASK**: performing a scheduled task
    **COLLECT_HDA_LOG**: collecting HDA logs
    **COLLECT_APS_LOG**: collecting application streaming server logs
    **CREATE_SERVER_SNAPSHOT**: creating a server snapshot
    **DELETE_SERVER_SNAPSHOT**: deleting a server snapshot
    **RESTORE_SERVER_SNAPSHOT**: restoring a server snapshot
    **BATCH_INSTALL_APP**: installing applications in batches
  items.[N].job_resource_info.resource_id
    string    Resource instance ID is displayed on the cloud service console. The value is globally unique and cannot be changed. The value contains up to 64 characters.
    Note: In specification change scenarios (including upgrading and downgrading), only the specifications are adjusted.
    Other information (such as resource ID and resource name) and running service data of the resource instance remain unchanged.
  items.[N].job_resource_info.resource_name
    string    Resource name. This field is mandatory in the scenario where a resource is created or a new resource name is available.
  items.[N].job_resource_info.cloud_service_type
    string    Cloud service type code. This field is mandatory in new purchase and specification change scenarios.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  items.[N].job_resource_info.resource_type
    string    Resource type code. This parameter is mandatory in new purchase and specification change scenarios.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  items.[N].job_resource_info.resource_spec_code
    string    Resource specification code. This field is mandatory in new purchase and specification change scenarios.
  items.[N].job_resource_info.spec_type.{*}
    object    Type of the specification that needs to be displayed and used for operations. Use multiple key-value pairs to specify different specification types.
    For example, the bandwidth can be shared or exclusive (shareable:true/false), and a disk can be system disk or data disk (root:true/false).
    This field is mandatory for shared bandwidth and shared disk setting.
  items.[N].job_resource_info.spec_size
    number    Specification size, such as the bandwidth and data disk size.
  items.[N].job_resource_info.measure
    integer    **specSize** unit code, for example, **GB** and **M**. This field is mandatory when **specSize** is set.
  items.[N].job_resource_info.processed_time
    string    Processing time.
  items.[N].job_resource_info.is_main_resource
    integer    Whether the resource specified by **resourceId** is a primary resource. This parameter is used only in service enabling scenario.
    **1**: yes.
    **0**: no.
  items.[N].job_resource_info.main_resources.[N].relative_resource_id
    string    Associated resource ID.
  items.[N].job_resource_info.main_resources.[N].relative_resource_name
    string    If a cloud resource has a name, **resourceName** is returned. If the value is empty, "" is returned.
  items.[N].job_resource_info.main_resources.[N].relative_type
    integer    * Association type, which describes the relationship between **relativeResourceId** and **resourceId**. Options:
       **0**: mounting (weak association), indicating that **relativeResourceId** and **resourceId** are associated with each other.
        * However, they can be used or make transactions separately without affecting the use of the entire cloud service, such as cloud servers and data disks. *
        **1**: binding (strong association), indicating that **relativeResourceId** and **resourceId** are strongly associated with each other.
         They must be used together for transactions. If either of them is missing, the entire cloud service is unavailable, such as cloud servers and data disks.
              The default value is **0** (mounting).
              This field is mandatory for **RelativeResource** in **subResources**, and optional for **RelativeResource** in **mainResources**.
  items.[N].job_resource_info.main_resources.[N].relative_cloud_service_type
    string    Depended cloud service type.
    - hws.service.type.ec2
  items.[N].job_resource_info.main_resources.[N].relative_resource_type
    string    Depended resource type.
    - hws.resource.type.vm
  items.[N].job_resource_info.main_resources.[N].extend_params
    string    Extended information in key-value pair format.
  items.[N].job_resource_info.extend_params
    string    **expireTime**: expiration time, used for Domain Name Service (DNS).
    UTC time. Format: yyyy-MM-ddTHH:mm:ssZ. Example: **2016-06-28T00:00:00Z**.
  items.[N].job_resource_info.old_resource_id
    string    This field is used only for ECS or BMS OS change.
    The resource ID changes with the cloud server OS.
    Enter the resource ID that was used before the change. This field is invalid if the resource ID does not change.
  items.[N].job_resource_info.old_cloud_service_type
    string    This field is used only for ECS or BMS OS change. Specifically, the cloud service type code changes with the cloud server OS.
    Enter the cloud service type code that was used before the change. This field is invalid if the cloud service type does not change.
  items.[N].job_resource_info.old_resource_type
    string    This parameter is used only for ECS or BMS OS change.
    The resource type code changes with the cloud server OS.
    Enter the old resource type code before the change. This field does not exist if the resource type does not change.
  items.[N].begin_time
    string    Task creation time.
  items.[N].end_time
    string    Task end time.
  items.[N].status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: successful
    **FAILED**: failed
    **ABNORMAL**: abnormal
    **ROLLBACK**: rolling back
    **ABORTING**: being terminated
  items.[N].error_code
    string    Error code of a failed task.
  items.[N].error_message
    string    Task failure cause.
  items.[N].project_id
    string    Project ID.
  items.[N].job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "id": "1",
      "job_id": "1",
      "job_resource_info": {
        "resource_id": "a1a1245-xxxx123d-1425af14",
        "resource_name": "APS-20220902093902-AYOASWQDEJ"
      },
      "job_type": "CREATE_SERVER",
      "project_id": "325f2346-xxxx123d-1425af14",
      "status": "WAITING"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
