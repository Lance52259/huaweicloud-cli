# BatchDisableAccessKeys

This API is used to disable the AK of an application.
> This API can be called only when the AK is in the enabled state.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys/disable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --access_key_ids.[N]
    required    array<string>    body    ID of the AK to be bound.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS BatchDisableAccessKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS BatchDisableAccessKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_key_ids": [
      {}
    ]
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS BatchDisableAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_key_ids.[N]
    array<string>    IDs of AKs to be disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key_ids": [
    "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb3"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
