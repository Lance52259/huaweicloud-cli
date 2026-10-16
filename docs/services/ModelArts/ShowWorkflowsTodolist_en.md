# ShowWorkflowsTodolist

This API is used to obtain the workflow to-do list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/todolist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts ShowWorkflowsTodolist --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].time
    string    Time.
  items.[N].duration
    integer    Duration.
  items.[N].workflow_id
    string    Workflow ID.
  items.[N].workflow_name
    string    Workflow name The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].execution_id
    string    Workflow execution ID.
  items.[N].step_name
    string    Step name.
  items.[N].step_title
    string    Step title.
  items.[N].status
    string    Status.
  total
    integer    Number of items in a to-do list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "duration": 366181,
      "execution_id": "837f989e-ff44-4089-90f5-ec6d790d339d",
      "status": "wait_inputs",
      "step_name": "service_step",
      "step_title": "install service",
      "time": "2022-10-28T15:31:43.409368+08:00",
      "workflow_id": "bd711470-e00f-422a-8da4-8a7fa06f4b8c",
      "workflow_name": "wf-test-service-xiahou"
    },
    {
      "duration": 366196,
      "execution_id": "2d235b72-c9e2-4277-9a10-b826746d38e7",
      "status": "wait_inputs",
      "step_name": "service_step",
      "step_title": "service_step",
      "time": "2022-10-28T15:31:28.753908+08:00",
      "workflow_id": "acf1a43e-3037-4e97-8438-d21fe38d31dd",
      "workflow_name": "workflow-service-infer2"
    },
    {
      "duration": 454391,
      "execution_id": "2d2affa3-892f-4b2f-87de-a22f8b8d018a",
      "status": "wait_inputs",
      "step_name": "condition_step",
      "step_title": "skip training",
      "time": "2022-10-27T15:01:33.644611+08:00",
      "workflow_id": "79232863-7d4c-4e36-af8a-b4030da7b525",
      "workflow_name": "MAssist_checkpoint_url_beta2_4dc3a098-2687-400a-a621-11fe1ff6542"
    },
    {
      "duration": 1059182,
      "execution_id": "0f2bb91c-3a60-49bd-a32e-190797d90ebd",
      "status": "wait_inputs",
      "step_name": "condition_step_test",
      "step_title": "condition_step_test",
      "time": "2022-10-20T15:01:42.650076+08:00",
      "workflow_id": "b94d87ad-ccc3-4d7a-ac3e-a4907ccf8247",
      "workflow_name": "MAssist_checkpoint_url2_c508a2ac-e146-42dd-8e5b-249dc4a117ee"
    },
    {
      "duration": 1059692,
      "execution_id": "2aa33bf2-7ddb-4401-adb9-627952a282e9",
      "status": "hold",
      "step_name": "labeling",
      "step_title": "data labeling",
      "time": "2022-10-20T14:53:13.05412+08:00",
      "workflow_id": "e6d01c2e-0ff7-42ea-a0da-363660b730bd",
      "workflow_name": "MAssist_checkpoint_url3_2086aa8f-09b7-4dae-b262-642d0d80519e"
    }
  ],
  "total": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
