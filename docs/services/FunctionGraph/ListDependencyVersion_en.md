# ListDependencyVersion

This API is used to query dependency versions.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/dependencies/{{depend_id}}/version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --depend_id
    required    string    path    Dependency ID.
  --marker
    optional    string    query    Final record queried last time. Default value: 0.
  --maxitems
    optional    string    query    Maximum number of items to return in a request.
```

## Examples

```bash
hcloud FunctionGraph ListDependencyVersion --cli-profile=profileName --project_id=value --depend_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dependencies.[N].id
    string    Dependency version ID.
  dependencies.[N].owner
    string    Dependency owner. public indicates that the dependency is public.
  dependencies.[N].link
    string    URL of the dependency in OBS.
  dependencies.[N].runtime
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
  dependencies.[N].etag
    string    Unique identifier of the dependency (MD5 verification value).
  dependencies.[N].size
    integer    Size of the dependency.
  dependencies.[N].name
    string    Dependency name.
  dependencies.[N].file_name
    string    Dependency file name.
  dependencies.[N].description
    string    Dependency description.
  dependencies.[N].version
    integer    Dependency version.
  dependencies.[N].last_modified
    integer    Time when the dependency was last updated.
  dependencies.[N].dep_id
    string    Dependency ID.
  dependencies.[N].is_shared
    boolean    Whether to share the dependency version. (discarded)
  next_marker
    integer    Next read position.
  count
    integer    Total number of dependencies.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 43,
  "dependencies": [
    {
      "etag": "35a893d9495b3e22259b2773996bc94d-6",
      "id": "6578de50-9a18-48fa-b84e-b2d36636e433",
      "link": "https://{obs_endpoint}/functionstage-examples/fg_test_pandas_1.1.3.zip",
      "name": "panda1.1.3",
      "owner": "public",
      "runtime": "Python3.6",
      "size": 31009808
    }
  ],
  "next_marker": 43
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
