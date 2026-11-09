# CreateDependencyVersion

This API is used to create a dependency version.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/dependencies/version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --depend_type
    required    string    body    Import mode. Options: obs and zip.
  --name
    required    string    body    Dependence name. It can contain a maximum of 96 characters, and must start with a letter and end with a letter or digit. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  --runtime
    required    string    body    Environment for executing a function. Options:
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
  --depend_file
    optional    string    body    This parameter is mandatory when depend_type is set to zip. It is in the file stream format and must be a ZIP file encoded using Base64. The size of the ZIP file cannot exceed 40 MB. For a larger file, upload it through OBS.
  --depend_link
    optional    string    body    URL of the dependency in the OBS console when depend_type is set to obs.
  --description
    optional    string    body    Description of the dependency, which can contain a maximum of 512 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph CreateDependencyVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateDependencyVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "depend_file": "UEsDBBQACAgIAGB/kVAAAAAAAAAAAAAAAAA",
    "depend_link": "https://{bucket}.{obs_endpoint}",
    "depend_type": "zip",
    "description": "smn python sdk",
    "name": "pillow-7.1.2",
    "runtime": "Java8"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph CreateDependencyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  dep_id
    string    Dependency ID.
  last_modified
    integer    Time when the dependency was last updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dep_id": "edbd67fa-f107-40b3-af75-a85f0577ad61",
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
