# CreateTicket

Create COC Change Or Incident Ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/{{ticket_type}}/tickets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_type
    required    string    path    ticket type
  --change_guides
    optional    string    body    Change Instruction ID.
  --change_notes
    optional    string    body    Change Description Information
  --change_scene_id
    optional    string    body    Change Scene ID.
  --change_scheme
    optional    string    body    Task Type.
  --change_type
    optional    string    body    Change Type.
  --commit_upload_attachment
    optional    string    body    Issue Ticket Attachment.
  --current_cloud_service_id
    optional    string    body    Cloud Service ID.
  --description
    optional    string    body    Issue Ticket Description Information
  --enterprise_project
    optional    string    body    Enterprise Project ID.
  --fount_time
    optional    integer    body    Occur Time.
  --is_start_process
    optional    boolean    body    Whether to start the process.
  --issue_contact_person
    optional    string    body    Ticket Responsible Person ID.
  --level
    optional    string    body    Ticket Level
  --location_id
    optional    string    body    Change Region ID.
  --plan_task_id
    optional    string    body    Job ID to be Executed.
  --plan_task_name
    optional    string    body    Job Name to be Executed.
  --plan_task_params
    optional    string    body    Parameter Information required for Job Execution.
  --plan_task_sub_type
    optional    string    body    Plan Sub-type.
  --regions
    optional    string    body    Region Ids.
  --root_cause_cloud_service
    optional    string    body    Cloud Service ID.
  --schedule_scenes
    optional    string    body    Ticket Responsible Person (from on-duty schedule). This value is the Schedule Scenario ID.
  --source
    optional    string    body    Ticket Source.
  --source_id
    optional    string    body    Ticket Source ID.
  --sub_tickets.[N]
    optional    array<string>    body    Change Sub-ticket Information. Contains the services and regions involved in the change ticket.
  --ticket_type
    optional    string    body    Issue ticket type.
  --title
    optional    string    body    Change Ticket Title
  --virtual_schedule_role
    optional    string    body    Problem Ticket Responsible Person (from on-duty schedule). This value is the Schedule Role ID.
  --virtual_schedule_type
    optional    string    body    Ticket Handler Type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateTicket --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateTicket --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "change_guides": "string",
    "change_notes": "Change Description Information",
    "change_scene_id": "string",
    "change_scheme": "string",
    "change_type": "change_type_conventional",
    "commit_upload_attachment": "string",
    "current_cloud_service_id": "string",
    "description": "Issue Ticket Description Information.",
    "enterprise_project": "string",
    "fount_time": 1716968654000,
    "is_start_process": true,
    "issue_contact_person": "string",
    "level": "string",
    "location_id": "string",
    "plan_task_id": "string",
    "plan_task_name": "string",
    "plan_task_params": "string",
    "plan_task_sub_type": "string",
    "regions": "string",
    "root_cause_cloud_service": "string",
    "schedule_scenes": "string",
    "source": "string",
    "source_id": "string",
    "sub_tickets": [
      {}
    ],
    "ticket_type": "string",
    "title": "Change Ticket Title",
    "virtual_schedule_role": "string",
    "virtual_schedule_type": "string"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.is_start_process_async
    boolean    Whether to start the process asynchronously.
  data.is_update_null
    boolean    Whether to resubmit empty fields.
  data.is_return_full_info
    boolean    Whether to return all fields.
  data.is_start_process
    boolean    Whether to start the process.
  data.ticket_id
    string    Number of the newly created work order.
  data.id
    string    Unique ID of the newly created work order.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "f9990e23-188f-4979-b5e8-57d265cfc90d",
    "is_return_full_info": false,
    "is_start_process": true,
    "is_start_process_async": true,
    "is_update_null": false,
    "ticket_id": "CM202506241152560174680890"
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
