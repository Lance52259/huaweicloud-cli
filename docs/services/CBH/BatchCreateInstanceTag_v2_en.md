# BatchCreateInstanceTag

This API is used to perform operations on a CBH tag.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID. Obtain its value by calling the list API.
  --action
    required    string    body    Action.
    - **create**
    - **delete**
  --tags.[N].key
    required    string    body    Tag key. A tag key can contain up to 128 characters.
  --tags.[N].value
    required    string    body    Tag value. Each value can contain a maximum of 255 characters.
  --sys_tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 characters.
  --sys_tags.[N].value
    optional    string    body    Tag value. Each value can contain a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH BatchCreateInstanceTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH BatchCreateInstanceTag/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH BatchCreateInstanceTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
