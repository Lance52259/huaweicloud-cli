# CreateEvent

This API is used to create a test event.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --content
    required    string    body    Test event content, which is a Base64-encoded JSON character string.
  --name
    required    string    body    Test event name. It must start with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed.
```

## Examples

```bash
hcloud FunctionGraph CreateEvent --cli-profile=profileName --project_id=value --function_urn=value --content=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Test event ID.
  name
    string    Test event name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "3b659dc0-12fc-40dc-aa05-a321d9424cb3",
  "name": "event-k9r3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
