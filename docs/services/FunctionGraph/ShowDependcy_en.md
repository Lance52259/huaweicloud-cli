# ShowDependcy

This API is used to query a specified dependency.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/dependencies/{{depend_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --depend_id
    required    string    path    Dependency ID.
```

## Examples

```bash
hcloud FunctionGraph ShowDependcy --cli-profile=profileName --project_id=value --depend_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Dependency ID.
  owner
    string    Dependency owner.
  link
    string    URL of the dependency in the OBS console.
  runtime
    string    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  etag
    string    Dependency ID.
  size
    integer    Dependency size.
  name
    string    Dependency name.
  description
    string    Dependency description.
  file_name
    string    Dependency file name.
  version
    integer    Dependence version.
  last_modified
    integer    Time when the dependency was last updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Python library for Kafka operations.",
  "etag": "83863be4b6c3a86aef995dbc83aae68f",
  "file_name": "python-kafka.zip",
  "id": "4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3",
  "link": "https://{bucket}.{obs_endpoint}/depends/****/4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3.zip",
  "name": "python-kafka",
  "owner": "*****",
  "runtime": "Python3.6",
  "size": 577118
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
