# ListJobResources

This API is used to view all resources in a project, including groups.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --kind
    optional    string    query    -
  --tags
    optional    string    query    -
```

## Examples

```bash
hcloud DLI ListJobResources --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].create_time
    integer    -
  groups.[N].details.[N].create_time
    integer    UNIX timestamp when a resource package is uploaded.
  groups.[N].details.[N].owner
    string    Owner of a resource package.
  groups.[N].details.[N].resource_name
    string    Resource name.
  groups.[N].details.[N].resource_type
    string    Resource type.
  groups.[N].details.[N].status
    string    Value UPLOADING indicates that the resource package group is being uploaded. Value READY indicates that the resource package has been uploaded. Value FAILED indicates that the resource package fails to be uploaded.
  groups.[N].details.[N].underlying_name
    string    Name of the resource packages in a queue.
  groups.[N].details.[N].update_time
    integer    UNIX timestamp when the uploaded resource package is updated.
  groups.[N].group_name
    string    -
  groups.[N].is_async
    boolean    -
  groups.[N].owner
    string    -
  groups.[N].resources.[N]
    array<string>    -
  groups.[N].status
    string    -
  groups.[N].update_time
    integer    -
  modules.[N].create_time
    integer    UNIX time when a module package is uploaded.
  modules.[N].description
    string    Module description.
  modules.[N].module_name
    string    Module name.
  modules.[N].module_type
    string    Module type.
  modules.[N].resources.[N]
    array<string>    List of names of resource packages contained in the group.
  modules.[N].status
    string    Value UPLOADING indicates that the module package is being uploaded. Value READY indicates that the module package has been uploaded. Value FAILED indicates that the module package fails to be uploaded.
  modules.[N].update_time
    integer    UNIX time when a module package is updated.
  resources.[N].create_time
    integer    UNIX timestamp when a resource package is uploaded.
  resources.[N].owner
    string    Owner of a resource package.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].resource_type
    string    Resource type.
  resources.[N].status
    string    Value UPLOADING indicates that the resource package group is being uploaded. Value READY indicates that the resource package has been uploaded. Value FAILED indicates that the resource package fails to be uploaded.
  resources.[N].underlying_name
    string    Name of the resource packages in a queue.
  resources.[N].update_time
    integer    UNIX timestamp when the uploaded resource package is updated.
  total
    integer    Total number of returned resource packages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_time": 0,
      "details": [
        {
          "create_time": "1521532893736",
          "owner": "string",
          "resource_name": "luxor-router-1.1.1.jar",
          "resource_type": "jar",
          "status": "READY",
          "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
          "update_time": "1521552364503"
        }
      ],
      "group_name": "string",
      "is_async": true,
      "owner": "string",
      "resources": [
        "string"
      ],
      "status": "string",
      "update_time": 0
    }
  ],
  "modules": [
    {
      "create_time": 0,
      "description": "jar dependencies required for genome analysis",
      "module_name": "sys.dli.gatk",
      "module_type": "jar",
      "resources": [
        "string"
      ],
      "status": "READY",
      "update_time": 0
    }
  ],
  "resources": [
    {
      "create_time": "1521532893736",
      "owner": "string",
      "resource_name": "luxor-router-1.1.1.jar",
      "resource_type": "jar",
      "status": "READY",
      "underlying_name": "3efffb4f-40e9-455e-8b5a-a23b4d355e46_luxor-router-1.1.1.jar",
      "update_time": "1521552364503"
    }
  ],
  "total": 1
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
