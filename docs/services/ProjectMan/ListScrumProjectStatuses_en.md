# ListScrumProjectStatuses

Queries the project status list.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/statuses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
  --tracker_id
    optional    integer    query    Work item type ID. 1: requirement; 2: task/task; 3: defect /Bug,5Epic,6Feature,7Story
```

## Examples

```bash
hcloud ProjectMan ListScrumProjectStatuses --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total Statuses
  issue_statuses.[N].id
    string    Status UUID
  issue_statuses.[N].status_id
    integer    Status Numeric ID
  issue_statuses.[N].name
    string    State Name
  issue_statuses.[N].tracker_ids.[N]
    array<integer>    List of associated work item types
  issue_statuses.[N].status_attribute.id
    integer    Status attribute ID.
  issue_statuses.[N].status_attribute.name
    string    Status Attribute Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issue_statuses": [
    {
      "id": "123cefde62004de2b62b5e8dd2c2b3af",
      "name": "New",
      "status_attribute": {
        "id": 1,
        "name": "string"
      },
      "status_id": 1,
      "tracker_ids": [
        0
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
