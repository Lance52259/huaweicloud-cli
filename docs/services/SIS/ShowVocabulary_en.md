# ShowVocabulary

Query vocabularies table by vocabularyId

- Service: SIS (SIS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vocabulary_id
    required    string    path    vocabulary id
```

## Examples

```bash
hcloud SIS ShowVocabulary --cli-profile=profileName --project_id=value --vocabulary_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vocabulary_id
    string    vocabulary id
  name
    string    the name of vocabularies table
  description
    string    the description of vocabularies table
  language
    string    the language of the vocabularies table, only support chinese_mandarin
  contents.[N]
    array<string>    specific vocabularies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contents": [
    "example"
  ],
  "description": "telepower specific description",
  "language": "chinese_mandarin",
  "name": "telepower",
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
