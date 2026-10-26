# ListSuggestions

This API is used to obtain the list of questions prompted when a user enters a question.

- Service: CBS (CBS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/qabots/{{qabot_id}}/suggestions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --qabot_id
    required    string    path    Q&A bot ID, which is in the UUID format. For example, 303a0a00-c88a-43e3-aa2f-d5b8b9832b02. This parameter is displayed in the Q&A Bot Name/ID column of the QABot console.
  --question
    required    string    body    Question entered by a user. If an empty string is entered, no data is returned. Enter 1 to 512 characters.
  --top
    optional    integer    body    Maximum number of prompted questions. The default value is 5. The value ranges from 1 to 10.
```

## Examples

```bash
hcloud CBS ListSuggestions --cli-profile=profileName --project_id=value --qabot_id=value --question=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  questions.[N]
    array<string>    List of recommended questions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "questions": [
    "Cloud desktop",
    "Desktop cloud unable to log in"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CBS.0022",
  "error_msg": "question can not be null"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
