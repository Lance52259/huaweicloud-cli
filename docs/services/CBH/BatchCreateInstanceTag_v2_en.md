# BatchCreateInstanceTag

This API is used to perform operations on a CBH tag.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CBH BatchCreateInstanceTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH BatchCreateInstanceTag/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

```bash
hcloud CBH BatchCreateInstanceTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
