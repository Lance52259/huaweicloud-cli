# CreateNote

This API is used to create comments.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/notes`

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
  --content
    required    string    body    Comment content.
  --type
    required    string    body    Comment type.
  --note_type
    optional    string    body    Comment action type.
  --war_room_id
    optional    string    body    ID of the commented object.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateNote/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateNote/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "Comment test.",
    "note_type": "note",
    "type": "textMessage",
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
hcloud SecMaster CreateNote/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  success
    boolean    Whether the request is successful.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
  data.data.content
    string    Comment content.
  data.id
    string    Unique UUID of a comment.
  data.is_deleted
    boolean    Whether it is deleted.
  data.marked_note
    boolean    Whether it is a comment.
  data.note_type
    string    Comment action type.
  data.project_id
    string    Project ID.
  data.type
    string    Comment type.
  data.user.id
    string    User ID.
  data.user.name
    string    Username.
  data.war_room_id
    string    ID of the commented object.
  data.workspace_id
    string    Workspace.
  data.content
    object    Comment details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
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
  },
  "message": "message",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
