# ListRuntimes

This API is used to obtain all supported runtime systems of application components.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/metadata/runtimes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ServiceStage ListRuntimes/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  runtimes
    array    Runtime list.
  runtimes.container_default_port
    integer    Default container port.
  runtimes.display_name
    string    Display name.
  runtimes.type_desc
    string    Type description.
  runtimes.type_name
    string    Type name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "runtimes": [
    {
      "container_default_port": 8080,
      "display_name": "Java 8",
      "type_desc": "Java 8 runtime server",
      "type_name": "Java8"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
