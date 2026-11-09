# UpdateProjectNoteRequiredAttributes

This API is used to create or update for project review comments.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/setting/note-required-attributes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_assignee_id_required
    optional    boolean    body    **Definition**
    Whether to select an assignee.
  --is_review_categories_required
    optional    boolean    body    **Definition**
    Whether to select a comment type.
  --is_review_modules_required
    optional    boolean    body    **Definition**
    Whether to select a comment module.
```

## Examples

```bash
hcloud CodeArtsRepo UpdateProjectNoteRequiredAttributes/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  note_required_attributes.[N].name
    string    **Definition**
    Mandatory field name.
    Description: Body
    Severity: Severity
    Assignee: AssigneeId
    Comment type: ReviewCategories
    Comment module: ReviewModules
  note_required_attributes.[N].is_required
    boolean    **Definition**
    Mandatory or not.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "note_required_attributes": [
    {
      "is_required": true,
      "name": "AssigneeId"
    },
    {
      "is_required": true,
      "name": "Body"
    },
    {
      "is_required": true,
      "name": "ReviewCategories"
    },
    {
      "is_required": true,
      "name": "ReviewModules"
    },
    {
      "is_required": true,
      "name": "Severity"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
