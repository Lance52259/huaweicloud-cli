# TagSatisfaction

This API is used when a user needs to give satisfaction evaluation on the answer returned by QABot.

- Service: CBS (CBS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/qabots/{{qabot_id}}/requests/{{request_id}}/satisfaction`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --qabot_id
    required    string    path    Q&A bot ID, which is in the UUID format. For example, 303a0a00-c88a-43e3-aa2f-d5b8b9832b02. This parameter is displayed in the Q&A Bot Name/ID column of the QABot console.
  --request_id
    required    string    path    Request ID.
  --degree
    required    integer    body    Satisfaction score. Currently, the value can be 1 (satisfied) or -1 (dissatisfied). Questions with dissatisfied answers will be added to the list of unresolved questions.
```

## Examples

```bash
hcloud CBS TagSatisfaction --cli-profile=profileName --project_id=value --qabot_id=value --request_id=value --degree=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID returned when the API is successfully called.
    This parameter is not included when the API fails to be called.
  updated_time
    string    Date and time when the satisfaction score is returned. The format is yyyy-MM-dd THH:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates Coordinated Universal Time (UTC).
    This parameter is not included when the API fails to be called.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "303a0a00-c88acd84440a81281e5a3a04f8b",
  "updated_time": "2017-02-07T17:34:02Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CBS.0099",
  "error_msg": "request body invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
