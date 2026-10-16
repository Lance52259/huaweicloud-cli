# ShowJob

Queries the job execution status.

**job_id**, which is returned after the creation of an Application Streaming server starts. **job_id** can be used for querying the job execution status.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/job/{{job_id}}`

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
hcloud WorkspaceApp ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.job_id
    string    Job ID.
  job.job_type
    integer    Task type. The value is fixed to **1**.
  job.job_status
    integer    Task execution status.
    **0**: failed (If a subscription fails, CBC refunds the fee to the customer after confirming the subscription status. If a change fails, an O&M service ticket is generated, and the fee will not be refunded to the customer.)
    **1**: successful (Request handling succeeded.)
    **2**: handling
    **3**: initializing
  job.sub_jobs.[N].job_id
    string    Subjob ID.
  job.sub_jobs.[N].job_type
    integer    Job type. The value is fixed to **2**, indicating a subjob.
  job.sub_jobs.[N].job_status
    integer    Job status. Options:
    **0**: failed.
    **1**: successful.
    **2**: processing.
    **3**: initializing.
  job.sub_jobs.[N].entities.[N].resource_id
    string    Resource instance ID is displayed on the cloud service console. The value is globally unique and cannot be changed. The value contains up to 64 characters.
    Note: In specification change scenarios (including upgrading and downgrading), only the specifications are adjusted.
    Other information (such as resource ID and resource name) and running service data of the resource instance remain unchanged.
  job.sub_jobs.[N].entities.[N].resource_name
    string    Resource name. This field is mandatory in the scenario where a resource is created or a new resource name is available.
  job.sub_jobs.[N].entities.[N].cloud_service_type
    string    Cloud service type code. This field is mandatory in new purchase and specification change scenarios.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  job.sub_jobs.[N].entities.[N].resource_type
    string    Resource type code. This parameter is mandatory in new purchase and specification change scenarios.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  job.sub_jobs.[N].entities.[N].resource_spec_code
    string    Resource specification code. This field is mandatory in new purchase and specification change scenarios.
  job.sub_jobs.[N].entities.[N].spec_type.{*}
    object    Type of the specification that needs to be displayed and used for operations. Use multiple key-value pairs to specify different specification types.
    For example, the bandwidth can be shared or exclusive (shareable:true/false), and a disk can be system disk or data disk (root:true/false).
    This field is mandatory for shared bandwidth and shared disk setting.
  job.sub_jobs.[N].entities.[N].spec_size
    number    Specification size, such as the bandwidth and data disk size.
  job.sub_jobs.[N].entities.[N].measure
    integer    **specSize** unit code, for example, **GB** and **M**. This field is mandatory when **specSize** is set.
  job.sub_jobs.[N].entities.[N].processed_time
    string    Processing time.
  job.sub_jobs.[N].entities.[N].is_main_resource
    integer    Whether the resource specified by **resourceId** is a primary resource. This parameter is used only in service enabling scenario.
    **1**: yes.
    **0**: no.
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_id
    string    Associated resource ID.
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_name
    string    If a cloud resource has a name, **resourceName** is returned. If the value is empty, "" is returned.
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_type
    integer    * Association type, which describes the relationship between **relativeResourceId** and **resourceId**. Options:
       **0**: mounting (weak association), indicating that **relativeResourceId** and **resourceId** are associated with each other.
        * However, they can be used or make transactions separately without affecting the use of the entire cloud service, such as cloud servers and data disks. *
        **1**: binding (strong association), indicating that **relativeResourceId** and **resourceId** are strongly associated with each other.
         They must be used together for transactions. If either of them is missing, the entire cloud service is unavailable, such as cloud servers and data disks.
              The default value is **0** (mounting).
              This field is mandatory for **RelativeResource** in **subResources**, and optional for **RelativeResource** in **mainResources**.
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_cloud_service_type
    string    Depended cloud service type.
    - hws.service.type.ec2
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_type
    string    Depended resource type.
    - hws.resource.type.vm
  job.sub_jobs.[N].entities.[N].main_resources.[N].extend_params
    string    Extended information in key-value pair format.
  job.sub_jobs.[N].entities.[N].extend_params
    string    **expireTime**: expiration time, used for Domain Name Service (DNS).
    UTC time. Format: yyyy-MM-ddTHH:mm:ssZ. Example: **2016-06-28T00:00:00Z**.
  job.sub_jobs.[N].entities.[N].old_resource_id
    string    This field is used only for ECS or BMS OS change.
    The resource ID changes with the cloud server OS.
    Enter the resource ID that was used before the change. This field is invalid if the resource ID does not change.
  job.sub_jobs.[N].entities.[N].old_cloud_service_type
    string    This field is used only for ECS or BMS OS change. Specifically, the cloud service type code changes with the cloud server OS.
    Enter the cloud service type code that was used before the change. This field is invalid if the cloud service type does not change.
  job.sub_jobs.[N].entities.[N].old_resource_type
    string    This parameter is used only for ECS or BMS OS change.
    The resource type code changes with the cloud server OS.
    Enter the old resource type code before the change. This field does not exist if the resource type does not change.
  job.sub_jobs.[N].begin_time
    string    Job start time.
  job.sub_jobs.[N].end_time
    string    Job end time.
  job.sub_jobs.[N].expected_end_time
    string    Estimated job processing end time of the cloud service. This parameter is valid only for jobs.
  job.sub_jobs.[N].execute_code
    string    Result code for job execution.
  job.sub_jobs.[N].execute_message
    string    Description of the execution result of the job and subjobs.
  job.begin_time
    string    Start time for handling a job.
  job.end_time
    string    End time for handling a job.
  job.expected_end_time
    string    Estimated job processing end time of the cloud service. This parameter is valid only for jobs.
  job.execute_code
    string    Result code for job execution.
  job.execute_message
    string    Description of the execution result of the job and subjobs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "begin_time": "2023-06-06T02:30:06Z",
    "end_time": "2023-06-06T02:45:49Z",
    "execute_code": "",
    "execute_message": "",
    "expected_end_time": "2023-06-06T15:55:57Z",
    "job_id": "575768277444198400",
    "job_status": 0,
    "job_type": 1,
    "sub_jobs": [
      {
        "begin_time": "2023-06-06T02:30:06Z",
        "end_time": "2023-06-06T02:45:49Z",
        "entities": [],
        "job_id": "575768277481947136",
        "job_status": 0,
        "job_type": 2
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
