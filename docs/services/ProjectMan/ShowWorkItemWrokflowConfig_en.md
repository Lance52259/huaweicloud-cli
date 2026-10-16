# ShowWorkItemWrokflowConfig

Querying the Work Item Transfer Configuration of a Dashboard Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/work-items/workflow/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --board_id
    required    string    query    Dashboard ID
```

## Examples

```bash
hcloud ProjectMan ShowWorkItemWrokflowConfig --cli-profile=profileName --project_id=value --board_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workflows.[N].parent_name
    string    Name of the parent status.
  workflows.[N].parent_type
    string    Parent Status Type
  workflows.[N].status_id
    string    Status ID.
  workflows.[N].name
    string    Event Name
  workflows.[N].status_type
    string    Specifies the account status. The value can be:
  workflows.[N].direct_to.[N].parent_name
    string    Name of the parent status.
  workflows.[N].direct_to.[N].parent_type
    string    Parent Status Type
  workflows.[N].direct_to.[N].status_id
    string    Status ID.
  workflows.[N].direct_to.[N].name
    string    Status Name
  workflows.[N].direct_to.[N].status_type
    string    Specifies the account status. The value can be:
  workflows.[N].direct_to.[N].enabled
    boolean    Indicates whether status transfer is enabled. The options are true (enabled) and false (disabled).
  workflows.[N].direct_to.[N].parent_id
    string    UUID of the parent status.
  workflows.[N].assign_to
    string    UUID of the handler.
  workflows.[N].comment
    string    Indicates the comment content.
  workflows.[N].required_assign
    boolean    Indicates whether the handler is mandatory.
  workflows.[N].required_notes
    boolean    Indicates whether the comment is mandatory.
  workflows.[N].field_type
    boolean    Indicates whether the value is a field value. The value true indicates that the handler information is the field value, and the value false indicates that the handler information is the user information. The value is fixed.
  workflows.[N].parent_id
    string    UUID of the parent status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workflows": [
    {
      "assign_to": "a360371833bf4c558f796fd707b44daf",
      "comment": "The call is transferred from state A to state B.",
      "direct_to": [
        {
          "enabled": false,
          "name": "R\u0026D",
          "parent_id": "beda5e42974c42a09e142faa1dc0fc98",
          "parent_name": "Developing",
          "parent_type": "IN_PROGRESS",
          "status_id": "d25fe91f7f6b489db5f804e66ac3b360",
          "status_type": "IN_PROGRESS"
        }
      ],
      "field_type": false,
      "name": "R\u0026D",
      "parent_id": "beda5e42974c42a09e142faa1dc0fc98",
      "parent_name": "Developing",
      "parent_type": "IN_PROGRESS",
      "required_assign": false,
      "required_notes": false,
      "status_id": "d25fe91f7f6b489db5f804e66ac3b360",
      "status_type": "IN_PROGRESS"
    }
  ]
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
