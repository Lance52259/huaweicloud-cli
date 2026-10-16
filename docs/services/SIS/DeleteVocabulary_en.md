# DeleteVocabulary

Delete vocabularies table by vocabulary id

- Service: SIS (SIS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vocabulary_id
    required    string    path    vocabulary id。
```

## Examples

```bash
hcloud SIS DeleteVocabulary --cli-profile=profileName --project_id=value --vocabulary_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vocabulary_id
    string    The id of the deleted vocabulary
  message
    string    Deleted successful message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "success",
  "vocabulary_id": "test0"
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
