# CreateProject

This API is used to create a software repository project.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v1/{{project_id}}/git/repos/{{namespace}}/projects`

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
    required    string    path    Namespace ID.
  --name
    required    string    body    Project name.
```

## Examples

```bash
hcloud ServiceStage CreateProject/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --namespace=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clone_url
    string    Clone URL.
  id
    string    Project ID.
  name
    string    Project name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clone_url": "https://demo@github.com/demo/microservices.git",
  "id": "189931",
  "name": "microservices"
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
