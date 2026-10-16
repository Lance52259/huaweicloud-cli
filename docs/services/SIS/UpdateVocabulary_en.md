# UpdateVocabulary

Update vocabularies table and return vocabulary id

- Service: SIS (SIS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vocabulary_id
    required    string    path    vocabulary id
  --contents.[N]
    required    array<string>    body    specific vocabularies
  --language
    required    string    body    the language of the vocabularies table, only support chinese_mandarin
  --name
    required    string    body    name of vocabularies table
  --description
    optional    string    body    description of vocabularies table
```

## Examples

1. Run `hcloud SIS UpdateVocabulary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS UpdateVocabulary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "value",
    "language": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value",
    "vocabulary_id": "value"
  }
}
```

```bash
hcloud SIS UpdateVocabulary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vocabulary_id
    string    vocabulary id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vocabulary_id": "CFD08A32-6176-4ad7-92F9-11ED015C8109"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SIS.0201",
  "error_msg": "***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
