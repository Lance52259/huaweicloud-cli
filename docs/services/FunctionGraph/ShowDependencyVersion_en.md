# ShowDependencyVersion

This API is used to query the details about a dependency version.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/dependencies/{{depend_id}}/version/{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --depend_id
    required    string    path    Dependency ID.
  --version
    required    string    path    dependency version.
```

## Examples

```bash
hcloud FunctionGraph ShowDependencyVersion --cli-profile=profileName --project_id=value --depend_id=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Dependency version ID.
  owner
    string    Dependency owner. public indicates that the dependency is public.
  link
    string    URL of the dependency in OBS.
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
    string    Unique identifier of the dependency (MD5 verification value).
  size
    integer    Size of the dependency.
  name
    string    Dependency name.
  description
    string    Dependency description.
  file_name
    string    Dependency file name.
  version
    integer    Dependency version.
  last_modified
    integer    Time when the dependency was last updated.
  dep_id
    string    Dependency ID.
  download_link
    string    Temporary download link of a dependency file.
  is_shared
    boolean    Whether to share the dependency version. (discarded)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Python library for Kafka operations.",
  "etag": "83863be4b6c3a86aef995dbc83aae68f",
  "file_name": "python-kafka.zip",
  "id": "4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3",
  "last_modified": 1660029887,
  "link": "https://{bucket}.{obs_endpoint}/depends/****/4f4ae4eb-dcdc-4dd3-bffd-79600bd972b3.zip",
  "name": "python-kafka",
  "owner": "*****",
  "runtime": "Python3.6",
  "size": 577118,
  "version": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
