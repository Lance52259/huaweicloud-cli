# ShowProjectDetail

This API is used to obtain repository information based on the clone URL.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/repos/project-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Repo-Auth
    required    string    header    Authorization name.
  --clone_url
    required    string    query    Clone URL of a repository.
```

## Examples

```bash
hcloud ServiceStage ShowProjectDetail/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --clone_url=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  namespace_id
    string    Namespace ID.
  namespace
    string    Namespace.
  project_id
    string    Repository project ID.
  project
    string    Repository project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "namespace": "test_cloud0001",
  "namespace_id": "c917125909af464692c98464d8bd155e",
  "project": "cas-javamvc1",
  "project_id": "503918"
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
