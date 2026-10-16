# ListTemplatesTwo

Sets whether a repository is in public or private state.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `PUT /v2/repositories/{{repository_uuid}}/template-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_uuid
    required    string    path    Specifies the repository ID.
  --template_type
    required    string    body    Template Type
  --code_description
    optional    string    body    Code Template Description
  --code_title
    optional    string    body    Code Template Name
  --creator_name
    optional    string    body    Name of the creator
  --entertype.[N]
    optional    array<string>    body    Template Type
  --languages.[N]
    optional    array<string>    body    Language
  --plateform.[N]
    optional    array<string>    body    Template Platform
```

## Examples

1. Run `hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "code_description": "value",
    "code_title": "value",
    "creator_name": "value",
    "entertype": [
      {}
    ],
    "languages": [
      {}
    ],
    "plateform": [
      {}
    ],
    "template_type": "value"
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result
    string    Result
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
