# CreateDevServerJob

This API is used to create a Lite Server task. It is used when you need to start a development, test, or deployment task on the Lite Server. Before using this API, ensure that you have the permission to create a task and the task configuration parameters meet the requirements. After the creation, the Lite Server task is created, and the task ID and other related information are returned. If you do not have the required permission, the parameters are incorrect, or the system resources are insufficient, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N].type
    required    string    body    **Definition**: Fine-grained task type.
    **Range**: **COMMON**, **DEVICE_LOG_COLLECT**, and others.
  --name
    required    string    body    Name.
  --server_ids.[N]
    required    array<string>    body    The list of DevServer instance IDs.
  --type
    required    string    body    **Definition**: Task template type.
    **Constraints**: The length is limited to 512 characters and cannot contain special characters &<>"'/.
    **Range**: **COMMON**, **SERVICE_DEPLOY**, and others.
    **Default Value**: N/A.
  --description
    optional    string    body    Description.
  --is_reboot
    optional    boolean    body    **Definition**: Specifies whether to restart the task after the task fails.
    **Constraints**: N/A.
    **Range**: **true** and **false**.
    **Default Value**: **false**.
  --items.[N].spec.{*}
    optional    string    body    **Definition**: Parameters required by the task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateDevServerJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateDevServerJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "is_reboot": true,
    "items": [
      {
        "spec": {
          "{*}": "value"
        },
        "type": "string"
      }
    ],
    "name": "string",
    "server_ids": [
      {}
    ],
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateDevServerJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: Creation time.
    **Range**: N/A
  update_at
    integer    **Definition**: Update time.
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
    integer    Creation time.
  tasks.[N].update_at
    integer    Update time.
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
  "create_at": 1755005748201,
  "description": "Task description.",
  "id": "64e004ec-6cb0-401f-a7c0-ec2557626b16",
  "items": [
    {
      "spec": {
        "version": "24.1.rc3.10"
      },
      "type": "HDK_UPGRADE"
    }
  ],
  "name": "hdk_upgrade_task",
  "status": "FINISHED",
  "tasks": [
    {
      "cloud_server": {
        "hps_ecs_id": "e2cb187a-4c4d-495c-a5f8-3de83a4e44ce",
        "id": "39aab8e4-add9-4c2a-8fb7-c3e477e23855",
        "type": "HPS"
      },
      "create_at": 1755005748201,
      "id": "64e004ec-ad30-4038-9af1-afd321a163ad",
      "message": "the message",
      "server_id": "66d210bc-023c-490a-8664-afd321a163ad",
      "server_name": "liteserver-978c-00001",
      "status": "SUCCESS",
      "update_at": 1755005931355
    }
  ],
  "template_id": "6f02d33b-a5d6-485c-8d73-480da5870512",
  "type": "ASCEND_SOFTWARE_UPGRADE",
  "update_at": 1755005931007,
  "user_name": "modelarts_user"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
