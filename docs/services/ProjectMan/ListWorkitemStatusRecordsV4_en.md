# ListWorkitemStatusRecordsV4

Querying the Status History of Work Items in a Dashboard Project by Page

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/work-items/status-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The minimum number of records on each page is 1 and the maximum number is 100.
  --offset
    optional    integer    query    The offset starts from 0.
```

## Examples

```bash
hcloud ProjectMan ListWorkitemStatusRecordsV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].work_item_record_id
    string    ID of a work item record. One work item corresponds to one record.
  records.[N].work_item_id
    string    Identifies a work item.
  records.[N].project_id
    string    Specifies the 32-bit ID of the devcloud project.
  records.[N].work_item_statuses.[N].id
    string    ID of a work item status change record. A new record ID is generated for each change.
  records.[N].work_item_statuses.[N].status.id
    string    Status ID of a work item.
  records.[N].work_item_statuses.[N].status.name
    string    Event Name
  records.[N].work_item_statuses.[N].status.type
    string    Work item status type. The options are as follows:
    BACKLOG ("Initialization"),
    READY("To be started"),
    IN_PROGRESS ("In Progress"),
    COMPLETE ("Completed"),
    DONE ("Ended"),
  records.[N].work_item_statuses.[N].status.description
    string    Description of the work item status.
  records.[N].work_item_statuses.[N].status.parent_status_id
    string    Parent status ID of the work item status.
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "project_id": "526cefde62004de2b62b5e8dd2c2b3af",
      "work_item_id": "4633454879781163008",
      "work_item_record_id": "7401906a85de466c81fd90e22824eb19",
      "work_item_statuses": [
        {
          "id": "7401906a85de466c81fd90e22824eb19",
          "status": {
            "description": "Indicates the initialization status.",
            "id": "d25fe91f7f6b489db5f804e66ac3b360",
            "name": "7401906a85de466c81fd90e22824eb19",
            "parent_status_id": "7401906a85de466c81fd90e22824aaaa",
            "type": "BACKLOG"
          }
        }
      ]
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
