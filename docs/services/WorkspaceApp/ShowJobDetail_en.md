# ShowJobDetail

Queries task execution statuses.

After a command of an asynchronous API (for creating an ECS, deleting an ECS, or rebuilding an image) is delivered, a job ID is returned, based on which you can query the execution status of the task.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v2/{{project_id}}/job/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud WorkspaceApp ShowJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  job_type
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
  begin_time
    string    Task creation time.
  end_time
    string    Task end time.
  status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: completed
    **FAILED**: failed
  sub_jobs_total
    integer    Total number of subtasks.
  sub_jobs.[N].id
    string    Subtask ID.
  sub_jobs.[N].job_type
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
  sub_jobs.[N].job_resource_info.resource_id
    string    Resource instance ID is displayed on the cloud service console. The value is globally unique and cannot be changed. The value contains up to 64 characters.
    Note: In specification change scenarios (including upgrading and downgrading), only the specifications are adjusted.
    Other information (such as resource ID and resource name) and running service data of the resource instance remain unchanged.
  sub_jobs.[N].job_resource_info.resource_name
    string    Resource name. This field is mandatory in the scenario where a resource is created or a new resource name is available.
  sub_jobs.[N].job_resource_info.cloud_service_type
    string    Cloud service type code. This field is mandatory in new purchase and specification change scenarios.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  sub_jobs.[N].job_resource_info.resource_type
    string    Resource type code. This parameter is mandatory in new purchase and specification change scenarios.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  sub_jobs.[N].job_resource_info.resource_spec_code
    string    Resource specification code. This field is mandatory in new purchase and specification change scenarios.
  sub_jobs.[N].job_resource_info.spec_type.{*}
    object    Type of the specification that needs to be displayed and used for operations. Use multiple key-value pairs to specify different specification types.
    For example, the bandwidth can be shared or exclusive (shareable:true/false), and a disk can be system disk or data disk (root:true/false).
    This field is mandatory for shared bandwidth and shared disk setting.
  sub_jobs.[N].job_resource_info.spec_size
    number    Specification size, such as the bandwidth and data disk size.
  sub_jobs.[N].job_resource_info.measure
    integer    **specSize** unit code, for example, **GB** and **M**. This field is mandatory when **specSize** is set.
  sub_jobs.[N].job_resource_info.processed_time
    string    Processing time.
  sub_jobs.[N].job_resource_info.is_main_resource
    integer    Whether the resource specified by **resourceId** is a primary resource. This parameter is used only in service enabling scenario.
    **1**: yes.
    **0**: no.
  sub_jobs.[N].job_resource_info.main_resources.[N].relative_resource_id
    string    Associated resource ID.
  sub_jobs.[N].job_resource_info.main_resources.[N].relative_resource_name
    string    If a cloud resource has a name, **resourceName** is returned. If the value is empty, "" is returned.
  sub_jobs.[N].job_resource_info.main_resources.[N].relative_type
    integer    * Association type, which describes the relationship between **relativeResourceId** and **resourceId**. Options:
       **0**: mounting (weak association), indicating that **relativeResourceId** and **resourceId** are associated with each other.
        * However, they can be used or make transactions separately without affecting the use of the entire cloud service, such as cloud servers and data disks. *
        **1**: binding (strong association), indicating that **relativeResourceId** and **resourceId** are strongly associated with each other.
         They must be used together for transactions. If either of them is missing, the entire cloud service is unavailable, such as cloud servers and data disks.
              The default value is **0** (mounting).
              This field is mandatory for **RelativeResource** in **subResources**, and optional for **RelativeResource** in **mainResources**.
  sub_jobs.[N].job_resource_info.main_resources.[N].relative_cloud_service_type
    string    Depended cloud service type.
    - hws.service.type.ec2
  sub_jobs.[N].job_resource_info.main_resources.[N].relative_resource_type
    string    Depended resource type.
    - hws.resource.type.vm
  sub_jobs.[N].job_resource_info.main_resources.[N].extend_params
    string    Extended information in key-value pair format.
  sub_jobs.[N].job_resource_info.extend_params
    string    **expireTime**: expiration time, used for Domain Name Service (DNS).
    UTC time. Format: yyyy-MM-ddTHH:mm:ssZ. Example: **2016-06-28T00:00:00Z**.
  sub_jobs.[N].job_resource_info.old_resource_id
    string    This field is used only for ECS or BMS OS change.
    The resource ID changes with the cloud server OS.
    Enter the resource ID that was used before the change. This field is invalid if the resource ID does not change.
  sub_jobs.[N].job_resource_info.old_cloud_service_type
    string    This field is used only for ECS or BMS OS change. Specifically, the cloud service type code changes with the cloud server OS.
    Enter the cloud service type code that was used before the change. This field is invalid if the cloud service type does not change.
  sub_jobs.[N].job_resource_info.old_resource_type
    string    This parameter is used only for ECS or BMS OS change.
    The resource type code changes with the cloud server OS.
    Enter the old resource type code before the change. This field does not exist if the resource type does not change.
  sub_jobs.[N].begin_time
    string    Task creation time.
  sub_jobs.[N].end_time
    string    Task end time.
  sub_jobs.[N].status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: successful
    **FAILED**: failed
    **ABNORMAL**: abnormal
    **ROLLBACK**: rolling back
    **ABORTING**: being terminated
  sub_jobs.[N].error_code
    string    Error code of a failed task.
  sub_jobs.[N].error_message
    string    Task failure cause.
  sub_jobs.[N].project_id
    string    Project ID.
  sub_jobs.[N].job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2023-06-06T02:30:06.836Z",
  "end_time": "2023-06-06T02:45:49.577Z",
  "id": "575768277444198400",
  "job_type": "CREATE_SERVER",
  "status": "SUCCESS",
  "sub_jobs": [
    {
      "begin_time": "2023-06-06T02:30:06.902Z",
      "end_time": "2023-06-06T02:45:49.564Z",
      "error_code": "",
      "error_message": "",
      "id": "575768277481947136",
      "job_id": "575768277444198400",
      "job_resource_info": {
        "resource_id": "a2a6f5af-cbf7-4242-8988-109426870886",
        "resource_name": "APS-20230606023006-YM08IXT04C"
      },
      "job_type": "CREATE_SERVER",
      "project_id": "a4da8115c9d8464ead3a38309130523f",
      "status": "SUCCESS"
    }
  ],
  "sub_jobs_total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
