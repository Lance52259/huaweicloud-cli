# GetDevServerJob

This API is used to obtain the details of a specified Lite Server job. It is used when you need to view the execution status, configuration parameters, and log information of a Lite Server job. Before using this API, ensure that the target Lite Server job exists and you have the view permission. After the query, the API returns the details of the specified Lite Server job, including the job ID, status, creation time, execution time, configuration parameters, and logs. If the target Lite Server job does not exist or you do not have the required permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/jobs/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server job ID.
    **Constraints**: Mandatory.
    **Range**: 1 to 64 characters
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetDevServerJob --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    string    **Definition**: Creation time.
    **Range**: N/A
  update_at
    string    **Definition**: Update time.
    **Range**: N/A
  id
    string    **Definition**: Task ID.
    **Range**: N/A
  name
    string    **Definition**: Task name.
    **Range**: N/A
  type
    string    **Definition**: Task template type.
    **Range**: **COMMON**, **SERVICE_DEPLOY**, and others.
  status
    string    **Definition**: Status.
    **Range**: **ACTIVE**.
  items.[N].type
    string    **Definition**: Fine-grained task type.
    **Range**: **COMMON**, **DEVICE_LOG_COLLECT**, and others.
  items.[N].spec.{*}
    string    **Definition**: Parameters required by the task.
  tasks.[N].id
    string    **Definition**: Task ID.
    **Range**: N/A.
  tasks.[N].server_id
    string    DevServer ID.
  tasks.[N].server_name
    string    DevServer name.
  tasks.[N].status
    string    **Definition**: Task status.
    **Range**: **PROCESSING**, **SUCCESS**, **FAILED**, and **SKIPPED**.
  tasks.[N].cloud_server.{*}
    string    Underlying ECS/BMS/HPS ID.
  tasks.[N].message
    string    Output information.
  tasks.[N].create_at
    string    Creation time.
  tasks.[N].update_at
    string    Update time.
  template_id
    string    **Definition**: Task template ID.
    **Range**: N/A
  user_name
    string    **Definition**: Information about the user who delivers the task.
    **Range**: N/A
  abnormal_count
    integer    **Definition**: number of nodes where the task fails.
    **Range**: N/A
  description
    string    **Definition**: Description.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_count": 0,
  "create_at": 1757558550702,
  "description": "Query Huawei Cloud AI software.",
  "id": "0319470a-7fad-452e-bff0-d3ba3bd83955",
  "items": [
    {
      "type": "HDK_QUERY"
    }
  ],
  "name": "software-query",
  "status": "FINISHED",
  "tasks": [
    {
      "cloud_server": {
        "id": "0c12a47a-0103-4fdb-bf85-7a09a8f53ac9",
        "type": "BMS"
      },
      "create_at": 1757558550733,
      "id": "0319470a-2524-4b1e-bb91-09e776701d78",
      "message": "Driver: 24.1.0.3 | Firmware: 7.5.0.5.220",
      "server_id": "3384bdb0-2d31-4fe9-946e-09e776701d78",
      "server_name": "liteserver-a2-aiserver-test",
      "status": "SUCCESS",
      "update_at": 1757558564470
    }
  ],
  "template_id": "2b087a09-e90d-414c-9b15-ffec45e400e7",
  "type": "ASCEND_SOFTWARE_QUERY",
  "update_at": 1757558564458,
  "user_name": "modelarts_user"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
