# UpdateRepoRolesPrivilege

Update repository permissions.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `PUT /cloudartifact/v5/repositories/{{role_id}}/privileges`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --role_id
    required    string    path    **Definition**:
    Role ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    None
  --privileges.[N].area_service_id
    required    string    body    **Definition**
    Region service ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  --privileges.[N].granted_object_path
    required    string    body    **Definition**
    Authorization object path.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  --privileges.[N].granted_object_type_id
    required    string    body    **Definition**
    Authorization object ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  --privileges.[N].operations
    required    string    body    **Definition**
    Operation permission. Use commas (,) to separate multiple permissions.
    **Constraints**
    N/A.
    **Range**
    **createrepository**, **editrepository**, **restore**, **deleterepository**, **physicdelete**, **restoreall**, **clearall**, **deleteorredeploy**, **downloadorview**, **import**, **upload**, and **export**.
    **Default value**
    None
  --privileges.[N].project_id
    required    string    body    **Definition**
    Project ID, which can be obtained by calling an API or from the console. For details about how to obtain the project ID, see *Obtaining a Project ID (CloudArtifact_api_0015.xml)*.
    **Constraints**
    The value contains 32 characters. Only letters and digits are supported.
    **Range**
    N/A.
    **Default value**
    None
  --privileges.[N].role_id
    required    string    body    **Definition**
    Role ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "privileges": [
      {
        "area_service_id": "string",
        "granted_object_path": "string",
        "granted_object_type_id": "string",
        "operations": "createrepository",
        "project_id": "string",
        "role_id": "string"
      }
    ]
  },
  "path": {
    "role_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N].role_id
    string    **Definition**
    Role ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].role_name
    string    **Definition**
    Role name.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].role_chinese_name
    string    **Definition**
    Role name (CN).
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].project_id
    string    **Definition**
    Project ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].area_service_id
    string    **Definition**
    Region service ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].granted_object_path
    string    **Definition**
    Authorization object path.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].granted_object_type_id
    string    **Definition**
    Authorization object ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].operations
    string    **Definition**
    Operation permission. Use commas (,) to separate multiple permissions.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.[N].operations_index.[N]
    array<integer>    **Definition**
    Operation permission index.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "area_service_id": "string",
      "granted_object_path": "string",
      "granted_object_type_id": "string",
      "operations": "createrepository",
      "operations_index": [
        0
      ],
      "project_id": "string",
      "role_chinese_name": "string",
      "role_id": "string",
      "role_name": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
