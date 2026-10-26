# ListDependencies

This API is used to query all dependencies.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/dependencies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dependency_type
    optional    string    query    Dependency type. Options: public, private, and all. Default value: all.
  --ispublic
    optional    string    query    Whether a dependency is public.
  --limit
    optional    string    query    Maximum number of dependencies that can be obtained in a query. Default value: 400.
  --marker
    optional    string    query    Final record queried last time. Default value: 0.
  --maxitems
    optional    string    query    Maximum number of items to return in a request.
  --name
    optional    string    query    Dependence name.
  --runtime
    optional    string    query    Environment for executing a function. Options:
    - Python2.7
    - Python3.6
    - Python3.9
    - Go1.8
    - Go1.x
    - Java8
    - Java11
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - Custom
    - PHP7.3
    - PHP8.3
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListDependencies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListDependencies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dependency_type": "value",
    "ispublic": "value",
    "limit": "value",
    "marker": "value",
    "maxitems": "value",
    "name": "value",
    "runtime": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListDependencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dependencies.[N].id
    string    Dependency ID.
  dependencies.[N].owner
    string    Dependency owner. public indicates a public dependency.
  dependencies.[N].link
    string    URL of the dependency in the OBS console.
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
    string    Dependency ID.
  dependencies.[N].size
    integer    Dependency size.
  dependencies.[N].name
    string    Dependency name.
  dependencies.[N].file_name
    string    Dependency file name.
  dependencies.[N].description
    string    Dependency description.
  dependencies.[N].version
    integer    dependency version
  dependencies.[N].last_modified
    integer    dependency update time
  next_marker
    integer    Next read location.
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
