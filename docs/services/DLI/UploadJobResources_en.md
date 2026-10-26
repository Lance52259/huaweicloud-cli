# UploadJobResources

This API is used to upload a package group to a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/resources`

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
    required    string    body    Name of the group to be created.
  --kind
    required    string    body    File type of a package group. If the same group of packages to be uploaded contains different file types, select file as the type of the file to be uploaded.
  --paths.[N]
    required    array<string>    body    List of OBS object paths. The OBS object path refers to the OBS object URL.
  --is_async
    optional    boolean    body    Whether to upload a resource package asynchronously.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UploadJobResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UploadJobResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group": "value",
    "is_async": true,
    "kind": "value",
    "paths": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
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
hcloud DLI UploadJobResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    UNIX timestamp when a package group is uploaded.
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
    boolean    Whether to upload a package group asynchronously.
  owner
    string    Owner of a resource package.
  resources
    array    List of names of resource packages contained in the group.
  status
    string    Status of a package group to be uploaded.
  update_time
    integer    UNIX timestamp when a package group is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1551334579654,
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
  "group_name": "gatk",
  "is_async": true,
  "owner": "string",
  "resources": [
    "string"
  ],
  "status": "READY",
  "update_time": 1551345369070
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
