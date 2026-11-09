# ListProjects

This API is used to obtain all projects in a namespace.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/repos/{{namespace}}/projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Repo-Auth
    required    string    header    Authorization name.
  --namespace
    required    string    path    Namespace ID.
```

## Examples

```bash
hcloud ServiceStage ListProjects/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --namespace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  projects.[N].id
    string    Project ID.
  projects.[N].name
    string    Project name.
  projects.[N].clone_url
    string    Clone URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "clone_url": "https://demo@github.com/demo/microservices.git",
      "id": "microservices",
      "name": "microservices"
    },
    {
      "clone_url": "https://demo@github.com/demo/spring-music.git",
      "id": "spring-music",
      "name": "spring-music"
    },
    {
      "clone_url": "https://demo@github.com/demo/springboot-webapp.git",
      "id": "springboot-webapp",
      "name": "springboot-webapp"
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
