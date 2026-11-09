# UpdateTask

This API is used to update to-do task information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    **Definition**
    ID of the to-do task.
    **Range**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --action
    optional    string    body    **Definition**
    Updated to-do action.
    - **TERMINATE**: terminates the to-do task.
    - **CONTINUE**: continues the to-do task.
    - **ADD_COMMENT**: adds a comment.
    - **DELETE_COMMENT**: deletes a comment.
    - **ADD_ATTACHMENT**: adds an attachment.
    - **DELETE_ATTACHMENT**: deletes an attachment.
    
    **Constraints**
    - **TERMINATE**: N/A
    - **CONTINUE**: N/A
    - **ADD_COMMENT**: must be used together with the request parameter **comment**.
    - **DELETE_COMMENT**: must be used together with the request parameter **comment_id**.
    - **ADD_ATTACHMENT**: must be used together with the request parameter **attachment_id**.
    - **DELETE_ATTACHMENT**: must be used together with the request parameter **attachment_id**.
    
    **Range**
    - TERMINATE
    - CONTINUE
    - ADD_COMMENT
    - DELETE_COMMENT 
    - ADD_ATTACHMENT
    - DELETE_ATTACHMENT
    
    **Default Value**
    **ADD_ATTACHMENT**: adds a comment.
  --attachment_id
    optional    string    body    Attachment ID.
  --comment
    optional    string    body    Comment content for the to-do task.
  --comment_id
    optional    string    body    Comment ID for the to-do task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateTask/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "TERMINATE",
    "attachment_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "comment": "string",
    "comment_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "path": {
    "project_id": "value",
    "task_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code. If the request is successful, the value is "00000000".
    **Range**
    N/A
  message
    string    **Definition**
    Error message description.
    **Range**
    N/A
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Whether the operation was successful.
    **Range**
    - **true**: successful
    - **false**: failed
  data.id
    string    **Definition**
    ID of the to-do task.
    **Range**
    N/A
  data.aopengine_task_id
    string    **Definition**
    Engine task ID of the to-do task.
    **Range**
    N/A
  data.name
    string    **Definition**
    Name of the to-do task.
    **Range**
    N/A
  data.project_id
    string    **Definition**
    Project ID for the to-do task.
    **Range**
    N/A
  data.description
    string    **Definition**
    Description of the to-do task.
    **Range**
    N/A
  data.create_time
    string    **Definition**
    To-do task creation time.
    **Range**
    N/A
  data.creator_id
    string    **Definition**
    Creator ID of the to-do task.
    **Range**
    system
  data.creator_name
    string    **Definition**
    Creator name of the to-do task.
    **Range**
    N/A
  data.update_time
    string    **Definition**
    To-do task update time.
    **Range**
    N/A
  data.modifier_id
    string    **Definition**
    Modifier ID of the to-do task.
    **Range**
    system
  data.modifier_name
    string    **Definition**
    Modifier name of the to-do task.
    **Range**
    N/A
  data.approveuser_id
    string    **Definition**
    ID of the to-do task reviewer.
    **Range**
    N/A
  data.approveuser_name
    string    **Definition**
    Username of the to-do task reviewer.
    **Range**
    N/A
  data.approver
    string    **Definition**
    Username of the to-do task reviewer
    **Range**
    N/A
  data.notes
    string    **Definition**
    Remarks of the to-do task.
    **Range**
    N/A
  data.definition_key
    string    **Definition**
    Workflow topology key of the to-do task node.
    **Range**
    N/A
  data.note
    string    **Definition**
    Remarks of the to-do task.
    **Range**
    N/A
  data.due_date
    string    **Definition**
    To-do task overdue time.
    **Range**
    The default value is the creation time plus 15 days.
  data.action_id
    string    **Definition**
    Workflow or playbook ID of the to-do task node.
    If **business_type** is **WORKFLOWPUBLISH or WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow ID.
    If **business_type** is **PLAYBOOKPUBLISH or PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook ID.
    **Range**
    N/A
  data.action_version_id
    string    **Definition**
    Workflow or playbook version ID of the to-do task node.
    If **business_type** is **WORKFLOWPUBLISH or WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow version ID.
    If **business_type** is **PLAYBOOKPUBLISH or PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook version ID.
    **Range**
    N/A
  data.action_instance_id
    string    **Definition**
    Workflow or playbook instance ID of the to-do task node.
    If **business_type** is **WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow instance ID.
    If **business_type** is **PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook instance ID.
    **Range**
    N/A
  data.workspace_id
    string    **Definition**
    ID of the workspace for the to-do task.
    **Range**
    N/A
  data.review_comments
    string    **Definition**
    Review comments of the to-do task.
    **Range**
    N/A
  data.view_parameters
    string    **Definition**
    Parameters for viewing to-do tasks.
    **Range**
    N/A
  data.handle_parameters
    string    **Definition**
    Manual processing parameters of the to-do task.
    **Range**
    N/A
  data.business_type
    string    **Definition**
    Service type of the to-do task.
    - **WORKFLOWPUBLISH**: workflow publishing
    - **WORKFLOWNODEAPPROVE**: workflow node review
    - **PLAYBOOKPUBLISH**: playbook publishing
    - **PLAYBOOKNODEAPPROVE**: playbook node review
    
    **Range**
    - WORKFLOWPUBLISH
    - WORKFLOWNODEAPPROVE
    - PLAYBOOKPUBLISH
    - PLAYBOOKNODEAPPROVE
  data.related_object
    string    **Definition**
    Name of the workflow or playbook associated with the to-do task.
    **Range**
    N/A
  data.attachment_id_list.[N]
    array<string>    **Definition**
    ID list of attachments of the to-do task node.
    **Range**
    N/A
  data.comments.[N].id
    string    **Definition**
    To-do task comment ID.
    **Range**
    N/A
  data.comments.[N].message
    string    **Definition**
    To-do task comment information.
    **Range**
    N/A
  data.comments.[N].user_id
    string    **Definition**
    ID of to-do task comment creator.
    **Range**
    N/A
  data.comments.[N].user_name
    string    **Definition**
    Name of the to-do task comment creator.
    **Range**
    N/A
  data.comments.[N].time
    integer    **Definition**
    Time when the to-do task comment is created.
    **Range**
    N/A
  data.status
    string    **Definition**
    Service type of the to-do task.
    - **waiting**: to be processed
    - **canceled**: canceled
    - **finished**: finished
    
    **Range**
    - waiting
    - canceled
    - finished
  data.due_handle
    string    **Definition**
    Handling method of expired to-do tasks.
    - **CONTINUE**: continues the execution
    - **INTERRUPT**: terminates the execution
    
    **Range**
    - CONTINUE
    - INTERRUPT
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "action_id": "e1426fd5-bf48-3b71-8f8e-d5ca1047f68b",
    "action_instance_id": "xxxxx",
    "action_version_id": "0696648d-9d20-4e21-b1fd-24f9a6f4918c",
    "aopengine_task_id": "3e4c170e-7cc9-11f0-9216-fa163e209978",
    "approver": "",
    "approveuser_id": "",
    "approveuser_name": "",
    "attachment_id_list": [],
    "business_type": "PLAYBOOKNODEAPPROVE",
    "comments": [],
    "create_time": "2025-08-19T14:53:42.424Z+0800",
    "creator_id": "",
    "creator_name": "XXXX",
    "definition_key": "Activity_1xkg6ju",
    "description": "",
    "due_date": "2025-09-03T14:53:42.398Z+0800",
    "due_handle": "",
    "handle_parameters": "",
    "id": "3e4c170e-7cc9-11f0-9216-fa163e209978",
    "modifier_id": "",
    "modifier_name": "",
    "name": "test task",
    "notes": "006",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "related_object": "test",
    "review_comments": "",
    "status": "waiting",
    "update_time": "2025-08-19T16:50:23.743Z+0800",
    "view_parameters": "",
    "workspace_id": "75645d0a-93b8-4a7f-a77c-e97009389445"
  },
  "message": "",
  "request_id": "",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
