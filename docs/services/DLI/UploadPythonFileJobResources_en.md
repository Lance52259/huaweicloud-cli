# UploadPythonFileJobResources

This API is used to upload a group of PyFile packages to a project. When a pyfile package group with the same name is uploaded, the new group overwrites the old group.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/resources/pyfiles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --USER-ID
    optional    string    header    -
  --group
    required    string    body    Name of a package group.
  --paths.[N]
    required    array<string>    body    List of OBS object paths. The OBS object path refers to the OBS object URL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UploadPythonFileJobResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UploadPythonFileJobResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group": "value",
    "paths": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UploadPythonFileJobResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    The UNIX timestamp when a resource group is uploaded.
  description
    string    Description of a resource group.
  details
    array    Details about a group resource package.
  details.create_time
    integer    UNIX time when a resource package is uploaded. The timestamp is expressed in milliseconds.
  details.is_async
    boolean    Whether to upload a resource package asynchronously.
  details.resource_name
    string    Resource name.
  details.resource_type
    string    Resource type.
  details.status
    string    Value UPLOADING indicates that the resource package group is being uploaded. Value READY indicates that the resource package has been uploaded. Value FAILED indicates that the resource package fails to be uploaded.
  details.underlying_name
    string    Name of the resource packages in a queue.
  details.update_time
    integer    UNIX time when the uploaded resource package is updated. The timestamp is in milliseconds.
  group_name
    string    Module name.
  is_async
    boolean    Whether to upload resource packages in asynchronous mode. The default value is false, indicating that the asynchronous mode is not used. You are advised to upload resource packages in asynchronous mode.
  module_name
    string    Name of a resource module.
  module_type
    string    Resource group type. jar: user JAR file; pyFile: user Python file; file: user file
  owner
    string    Owner of a resource package.
  resources
    array    List of resource package names contained in the resource group.
  status
    string    Value UPLOADING indicates that the resource package group is being uploaded. Value READY indicates that the module package has been uploaded. Value FAILED indicates that the module package fails to be uploaded.
  update_time
    integer    The UNIX timestamp when a resource group is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1521532893736,
  "description": "string",
  "details": [
    {
      "create_time": 0,
      "is_async": true,
      "resource_name": "string",
      "resource_type": "gatk",
      "status": "string",
      "underlying_name": "string",
      "update_time": 0
    }
  ],
  "group_name": "string",
  "is_async": true,
  "module_name": "string",
  "module_type": "string",
  "owner": "string",
  "resources": [
    "string"
  ],
  "status": "READY",
  "update_time": 1521552364503
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
