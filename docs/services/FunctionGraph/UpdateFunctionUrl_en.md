# UpdateFunctionUrl

This API is used to update the URL of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/function-url`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --auth_type
    required    string    body    URL authentication mode.
  --cors.is_cors
    optional    boolean    body    Whether CORS is supported.
```

## Examples

```bash
hcloud FunctionGraph UpdateFunctionUrl --cli-profile=profileName --project_id=value --function_urn=value --auth_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auth_type
    string    URL authentication mode.
  cors.is_cors
    boolean    Whether CORS is supported.
  function_url
    string    Function URL.
  create_time
    string    Time when the URL was created.
  last_modified_time
    string    Time when the URL was last modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": "",
  "cors": {
    "is_cors": false
  },
  "create_time": "",
  "function_url": "",
  "last_modified_time": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
