# UpdateGroupNoteRequiredAttributes

This API is used to create or update the mandatory items for repository group review comments.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/groups/{{group_id}}/setting/note-required-attributes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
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

1. Run `hcloud CodeArtsRepo UpdateGroupNoteRequiredAttributes/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateGroupNoteRequiredAttributes/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_assignee_id_required": true,
    "is_review_categories_required": true,
    "is_review_modules_required": true
  },
  "path": {
    "group_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateGroupNoteRequiredAttributes/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
