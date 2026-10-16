# UpdateAppGroups

This API is used to modify a group.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/projects/{{project_id}}/applications/groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Group ID
  --name
    required    string    body    Group name
```

## Examples

```bash
hcloud CodeArtsDeploy UpdateAppGroups --cli-profile=profileName --project_id=value --group_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Group ID
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "a958794f9f4f4a24a96950c9cb279a4d",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
