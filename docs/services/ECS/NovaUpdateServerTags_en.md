# NovaUpdateServerTags

This API is used to add tags to an ECS.

You are required to use the HTTP header X-OpenStack-Nova-API-Version: 2.26 to specify the microversion on the client.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v2.1/{{project_id}}/servers/{{server_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --tags.[N]
    required    array<string>    body    Specifies ECS tags.
    
    A maximum of 50 tags can be configured, and each tag can contain up to 80 characters.
```

## Examples

1. Run `hcloud ECS NovaUpdateServerTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaUpdateServerTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaUpdateServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N]
    array<string>    Specifies ECS tags.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    "baz",
    "foo",
    "qux"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
