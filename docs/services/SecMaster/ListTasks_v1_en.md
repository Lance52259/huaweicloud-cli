# ListTasks

This API is used to query the to-do list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --business_type
    optional    string    query    **Definition**
    Service type of the to-do task.
    - **WORKFLOWPUBLISH**: workflow publishing
    - **WORKFLOWNODEAPPROVE**: workflow node review
    - **PLAYBOOKPUBLISH**: playbook publishing
    - **PLAYBOOKNODEAPPROVE**: playbook node review
    
    **Constraints**
    N/A
    **Range**
    - WORKFLOWPUBLISH
    - WORKFLOWNODEAPPROVE
    - PLAYBOOKPUBLISH
    - PLAYBOOKNODEAPPROVE
    
    **Default Value**
    N/A
  --creator_name
    optional    string    query    **Definition**
    Creator of the to-do task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --from_date
    optional    string    query    **Definition**
    Start time. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Page size of to-do tasks.
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    10
  --name
    optional    string    query    **Definition**
    Name of the to-do task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --note
    optional    string    query    **Definition**
    Remarks of the to-do task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Request offset.
    **Constraints**
    N/A
    **Range**
    0-9999
    **Default Value**
    0
  --query_type
    optional    string    query    **Definition**
    To-do task type.
    - **my_todo**: task to be handled.
    - **all_handled**: task that has been handled.
    
    **Constraints**
    N/A
    **Range**
    - my_todo
    - all_handled 
    
    **Default Value**
    my_todo
  --sort_dir
    optional    string    query    **Definition**
    Sorting mode of to-do tasks.
    - **ASC**: sorting in ascending order
    - **DESC**: sorting in descending order
    
    **Constraints**
    N/A
    **Range**
    - ASC
    - DESC
    
    **Default Value**
    DESC
  --sort_key
    optional    string    query    **Definition**
    Sort fields of the to-do task.
    - **create_time**: Tasks are sorted by creation time.
    - **update_time**: Tasks are sorted by update time.
    
    **Constraints**
    N/A
    **Range**
    - **create_time**
    - **update_time**
    
    **Default Value**
    - **create_time**
  --to_date
    optional    string    query    **Definition**
    End time. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListTasks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListTasks/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "business_type": "value",
    "creator_name": "value",
    "from_date": "value",
    "limit": 1,
    "name": "value",
    "note": "value",
    "offset": 1,
    "query_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "to_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  total
    number    **Definition**
    Total number of to-do tasks.
    **Range**
    N/A
  page
    number    **Definition**
    Request offset.
    **Range**
    1 to 100
  size
    number    **Definition**
    Size of the to-do task page.
    **Range**
    1 to 100
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Successful or not.
    **Range**
    - **true**: successful.
    - **false**: failed
  data.[N].id
    string    **Definition**
    ID of the to-do task.
    **Range**
    N/A
  data.[N].aopengine_task_id
    string    **Definition**
    Engine task ID of the to-do task.
    **Range**
    N/A
  data.[N].name
    string    **Definition**
    Name of the to-do task.
    **Range**
    N/A
  data.[N].project_id
    string    **Definition**
    Project ID for the to-do task.
    **Range**
    N/A
  data.[N].description
    string    **Definition**
    Description of the to-do task.
    **Range**
    N/A
  data.[N].create_time
    string    **Definition**
    To-do task creation time.
    **Range**
    N/A
  data.[N].creator_id
    string    **Definition**
    Creator ID of the to-do task.
    **Range**
    system
  data.[N].creator_name
    string    **Definition**
    Creator name of the to-do task.
    **Range**
    N/A
  data.[N].update_time
    string    **Definition**
    To-do task update time.
    **Range**
    N/A
  data.[N].modifier_id
    string    **Definition**
    Modifier ID of the to-do task.
    **Range**
    system
  data.[N].modifier_name
    string    **Definition**
    Modifier name of the to-do task.
    **Range**
    N/A
  data.[N].approveuser_id
    string    **Definition**
    ID of the to-do task reviewer.
    **Range**
    N/A
  data.[N].approveuser_name
    string    **Definition**
    Username of the to-do task reviewer.
    **Range**
    N/A
  data.[N].approver
    string    **Definition**
    Username of the to-do task reviewer
    **Range**
    N/A
  data.[N].notes
    string    **Definition**
    Remarks of the to-do task.
    **Range**
    N/A
  data.[N].definition_key
    string    **Definition**
    Workflow topology key of the to-do task node.
    **Range**
    N/A
  data.[N].note
    string    **Definition**
    Remarks of the to-do task.
    **Range**
    N/A
  data.[N].due_date
    string    **Definition**
    To-do task overdue time.
    **Range**
    The default value is the creation time plus 15 days.
  data.[N].action_id
    string    **Definition**
    Workflow or playbook ID of the to-do task node.
    If **business_type** is **WORKFLOWPUBLISH or WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow ID.
    If **business_type** is **PLAYBOOKPUBLISH or PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook ID.
    **Range**
    N/A
  data.[N].action_version_id
    string    **Definition**
    Workflow or playbook version ID of the to-do task node.
    If **business_type** is **WORKFLOWPUBLISH or WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow version ID.
    If **business_type** is **PLAYBOOKPUBLISH or PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook version ID.
    **Range**
    N/A
  data.[N].action_instance_id
    string    **Definition**
    Workflow or playbook instance ID of the to-do task node.
    If **business_type** is **WORKFLOWNODEAPPROVE**, the value of this parameter is the workflow instance ID.
    If **business_type** is **PLAYBOOKNODEAPPROVE**, the value of this parameter is the playbook instance ID.
    **Range**
    N/A
  data.[N].workspace_id
    string    **Definition**
    ID of the workspace for the to-do task.
    **Range**
    N/A
  data.[N].review_comments
    string    **Definition**
    Review comments of the to-do task.
    **Range**
    N/A
  data.[N].view_parameters
    string    **Definition**
    Parameters for viewing to-do tasks.
    **Range**
    N/A
  data.[N].handle_parameters
    string    **Definition**
    Manual processing parameters of the to-do task.
    **Range**
    N/A
  data.[N].business_type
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
  data.[N].related_object
    string    **Definition**
    Name of the workflow or playbook associated with the to-do task.
    **Range**
    N/A
  data.[N].attachment_id_list.[N]
    array<string>    **Definition**
    ID list of attachments of the to-do task node.
    **Range**
    N/A
  data.[N].comments.[N].id
    string    **Definition**
    To-do task comment ID.
    **Range**
    N/A
  data.[N].comments.[N].message
    string    **Definition**
    To-do task comment information.
    **Range**
    N/A
  data.[N].comments.[N].user_id
    string    **Definition**
    ID of to-do task comment creator.
    **Range**
    N/A
  data.[N].comments.[N].user_name
    string    **Definition**
    Name of the to-do task comment creator.
    **Range**
    N/A
  data.[N].comments.[N].time
    integer    **Definition**
    Time when the to-do task comment is created.
    **Range**
    N/A
  data.[N].status
    string    **Definition**
    Service type of the to-do task.
    - **waiting**: to be processed
    - **canceled**: canceled
    - **finished**: finished
    
    **Range**
    - waiting
    - canceled
    - finished
  data.[N].due_handle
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
  "data": [
    {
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
    }
  ],
  "message": "",
  "page": 1,
  "request_id": "",
  "size": 50,
  "success": true,
  "total": 1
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
