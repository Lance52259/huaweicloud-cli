# ListLogStreamIndex

Query the log stream index.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/stream/{{stream_id}}/index/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Log group ID. For details about how to obtain the log group ID, see Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID.
  --stream_id
    required    string    path    Log stream ID. For details about how to obtain the log stream ID, see Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID.
```

## Examples

```bash
hcloud LTS ListLogStreamIndex --cli-profile=profileName --project_id=value --group_id=value --stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fields": [
    {
      "ascii": [],
      "caseSensitive": false,
      "fieldName": "field1",
      "fieldType": "string",
      "includeChinese": true,
      "ltsSubFieldsInfoList": null,
      "quickAnalysis": true,
      "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\\\?\\n\\t\\r"
    },
    {
      "ascii": [],
      "caseSensitive": false,
      "fieldName": "field2",
      "fieldType": "string",
      "includeChinese": true,
      "ltsSubFieldsInfoList": null,
      "quickAnalysis": true,
      "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\\\?\\n\\t\\r"
    }
  ],
  "fullTextIndex": {
    "ascii": [],
    "caseSensitive": true,
    "enable": true,
    "includeChinese": false,
    "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\n\\t\\r"
  },
  "logStreamId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "SVCSTG.ALS.200201",
  "errorMessage": "Query Param is error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0102",
  "error_msg": "Query empty."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
