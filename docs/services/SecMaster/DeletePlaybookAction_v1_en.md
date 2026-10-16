# DeletePlaybookAction

This API is used to delete a playbook workflow.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/actions/{{action_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action_id
    required    string    path    Playbook workflow ID.
  --version_id
    required    string    path    Playbook version ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster DeletePlaybookAction/v1 --cli-profile=profileName --project_id=value --action_id=value --version_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Response message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "message": "success"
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
