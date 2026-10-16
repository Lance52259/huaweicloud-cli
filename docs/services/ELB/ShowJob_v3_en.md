# ShowJob

This API is used to query the status of an asynchronous task like copying or upgrading a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    **Definition**: Specifies the task ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.status
    string    Specifies the task status.
  job.begin_time
    string    Specifies the time when the task was started.
  job.end_time
    string    Specifies the time when the task was ended.
  job.job_id
    string    Specifies the task ID.
  job.job_type
    string    Specifies the task type.
  job.error_code
    string    Specifies the task error code.
  job.error_msg
    string    Specifies the task error message.
  job.project_id
    string    Specifies the project ID.
  job.resource_id
    string    **Definition**: Specifies the resource ID.
  job.sub_jobs.[N]
    array<string>    **Definition**: Specifies the subtask by asynchronous query.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "begin_time": "2024-03-23T08:20:42Z",
    "end_time": "2024-03-23T08:49:11Z",
    "error_code": "",
    "error_msg": "",
    "job_id": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6",
    "job_type": "UPGRADE",
    "project_id": "7b7705dce1e847b08b3b16dda67fec24",
    "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
    "status": "COMPLETE",
    "sub_jobs": [
      {
        "begin_time": "2024-03-23T08:47:11Z",
        "end_time": "2024-03-23T08:47:11Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "481a5ab3-b3ff-46fa-b074-d3b8e09ab9cb",
        "job_type": "UPGRADE_TRAFFIC_SWITCH",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      },
      {
        "begin_time": "2024-03-23T08:20:42Z",
        "end_time": "2024-03-23T08:46:44Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "c4cf4e5b-fa53-427d-ad43-497e7a876c2e",
        "job_type": "UPGRADE_INIT",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      },
      {
        "begin_time": "2024-03-23T08:49:11Z",
        "end_time": "2024-03-23T08:49:11Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "ee56e027-5d52-4bd9-abba-9821a742a466",
        "job_type": "UPGRADE_COMPLETE",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      }
    ]
  },
  "request_id": "39551f69-3c49-4200-8ad3-73f9a8b4a3e4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
