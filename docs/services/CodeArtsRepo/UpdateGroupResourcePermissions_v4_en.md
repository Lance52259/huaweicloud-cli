# UpdateGroupResourcePermissions

This API is used to update the code group permission matrix configurations.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/permissions/{{resource_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --resource_id
    required    integer    path    **Definition**
    Resource ID, which is the ID in the data obtained from the API for obtaining the repository group permission resource point list.
    **Default Value**
    N/A
  --data.[N].permissions.[N].enabled
    optional    boolean    body    **Definition**:
    Permission point status
    **Value range**:
    - true: enabled
    - false: disabled
  --data.[N].permissions.[N].permission_id
    optional    integer    body    **Definition**:
    Permission point ID
    **Value range**:
    N/A
  --data.[N].role_id
    optional    string    body    **Definition**:
    Role ID
    **Value range**:
    N/A
  --data.[N].role_name
    optional    string    body    **Definition**:
    Role name
    **Value range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": [
      {
        "permissions": [
          {
            "enabled": true,
            "permission_id": 0
          }
        ],
        "role_id": "string",
        "role_name": "string"
      }
    ]
  },
  "path": {
    "group_id": 1,
    "resource_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    integer    Response status code.
  message
    string    Returned information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "",
  "status": 200
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
