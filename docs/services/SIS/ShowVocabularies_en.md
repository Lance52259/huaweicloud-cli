# ShowVocabularies

query all the vocabularies table list which belongs to the user

- Service: SIS (SIS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asr/vocabularies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number of entries displayed per page
  --offset
    optional    integer    query    Page number offset, which means that the query starts from this page number offset, offset is greater than or equal to 0
  --name
    optional    string    body    the name of vocabularies table
```

## Examples

```bash
hcloud SIS ShowVocabularies --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    the count of the vocabularies table
  result.[N].vocabulary_id
    string    vocabulary id
  result.[N].name
    string    the name of vocabularies table
  result.[N].language
    string    the language of the vocabularies table, only support chinese_mandarin
  result.[N].description
    string    the description of vocabularies table
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "result": [
    {
      "desc": "no desc",
      "language": "chinese_mandarin",
      "name": "weather",
      "vocabulary_id": "5F85A74C-BED9-4a15-B66E-039251D877D6"
    },
    {
      "desc": "no desc",
      "language": "chinese_mandarin",
      "name": "war",
      "vocabulary_id": "50875954-7328-42ab-B236-B3EC6E22207A"
    }
  ]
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
