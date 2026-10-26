# ListResources

Querying the List of Resources

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLF ListResources --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  resources.[N].name
    string    -
  resources.[N].type
    string    -
  resources.[N].location
    string    OBS path of the resource file
  resources.[N].dependFiles.[N]
    array<string>    -
  resources.[N].desc
    string    -
  resources.[N].directory
    string    Directory for storing the resource
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
