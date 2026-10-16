# ListHooks

This API is used to obtain a project hook

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/hooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Repo-Auth
    required    string    header    Authorization name.
  --namespace
    required    string    path    Namespace ID or URL code name.
  --project
    required    string    path    Repository project ID. If the value contains a slash (/), replace it with a colon (:).
```

## Examples

```bash
hcloud ServiceStage ListHooks/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --namespace=value --project=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hooks
    array    Hook list.
  hooks.callback_url
    string    Callback URL.
  hooks.id
    string    Hook ID.
  hooks.type
    string    Hook type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hooks": [
    {
      "callback_url": "http://example.com/hook",
      "id": "131133084",
      "type": "github"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
