# ListNotes

This API is used to query the comment list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/notes/search`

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
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --from_date
    optional    string    body    Search start time.
  --limit
    optional    integer    body    The maximum number of records can be returned on each page for a pagination query. The value starts from 1.
  --offset
    optional    integer    body    Pagination query parameter. This parameter specifies the start position of the query result. The value starts from **0**.
  --order
    optional    string    body    Sorting order, which can be ascending or descending.
  --sort_by
    optional    string    body    Sorting field.
  --to_date
    optional    string    body    Search end time.
  --war_room_id
    optional    string    body    ID of the commented object.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListNotes/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListNotes/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from_date": "2022-04-11T03:19:11Z+0800",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2022-04-11T03:19:11Z+0800",
    "war_room_id": "123"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListNotes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  total
    integer    Total records.
  size
    integer    Records on each page.
  page
    integer    Current page number.
  success
    boolean    Whether the request is successful.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
  data.[N].data.content
    string    Comment content.
  data.[N].id
    string    Unique UUID of a comment.
  data.[N].is_deleted
    boolean    Whether it is deleted.
  data.[N].marked_note
    boolean    Whether it is a comment.
  data.[N].note_type
    string    Comment action type.
  data.[N].project_id
    string    Project ID.
  data.[N].type
    string    Comment type.
  data.[N].user.id
    string    User ID.
  data.[N].user.name
    string    Username.
  data.[N].war_room_id
    string    ID of the commented object.
  data.[N].workspace_id
    string    Workspace.
  data.[N].content
    object    Comment details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "content": {
        "come_from": "demo_user",
        "occurred_time": "2025-11-21T16:04:32.946Z+0800",
        "value": "\u003cp\u003enote test\u003c/p\u003e"
      },
      "create_time": "2025-11-20T15:41:37.959Z+0800",
      "data": {
        "content": "note test"
      },
      "id": "d235cdb7-3664-474b-9ab5-7f7a9356d5e3",
      "is_deleted": false,
      "marked_note": true,
      "note_type": "note",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "type": "textMessage",
      "update_time": "2025-11-20T15:41:37.959Z+0800",
      "user": {
        "id": "demo_user",
        "name": "demo_user"
      },
      "war_room_id": "771b4a74-6f59-4b47-89ac-c8e4d6c13032",
      "workspace_id": "2b6b8a42-fd71-437f-8f3b-81160bf21418"
    }
  ],
  "message": "message",
  "page": 0,
  "size": 5,
  "success": true,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
