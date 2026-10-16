# ShowStructTemplate

This interface is used to query the structured configuration of a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/struct/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --logGroupId
    required    string    query    Log group ID
  --logStreamId
    required    string    query    Log stream ID
```

## Examples

```bash
hcloud LTS ShowStructTemplate --cli-profile=profileName --project_id=value --logGroupId=value --logStreamId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_info
    object    Kafka information
  cluster_info.cluster_name
    string    test
  cluster_info.kafka_bootstrap_servers
    string    test
  cluster_info.kafka_ssl_enable
    boolean    test
  custom_time_info
    string    -
  custom_time_info.enable
    boolean    -
  custom_time_info.key
    string    -
  custom_time_info.time_format
    string    -
  custom_time_info.value
    string    -
  demoFields
    array    Structured field
  demoFields.content
    string    Field Content
  demoFields.fieldName
    string    Field Name
  demoFields.index
    integer    Code
  demoFields.isAnalysis
    boolean    Structured approach
  demoFields.type
    string    Field Data Type
  demoLabel
    string    Test
  demoLog
    string    Sample Log
  id
    string    id
  logGroupId
    string    Log group ID
  logStreamId
    string    Log stream ID
  projectId
    string    project ID
  regex
    string    To be compatible with the foreground data format
  rule
    object    Structured approach
  rule.param
    string    Test
  rule.type
    string    structured type
  tagFields
    array    Keyword Details
  tagFields.content
    string    content
  tagFields.fieldName
    string    Field Name
  tagFields.index
    integer    Field Name
  tagFields.isAnalysis
    boolean    Parse
  tagFields.type
    string    Field Type
  templateName
    string    Test
  uploadOriginalLog
    boolean    -
  uploadParseFailedLog
    boolean    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_info": {
    "cluster_name": "string",
    "kafka_bootstrap_servers": "string",
    "kafka_ssl_enable": true
  },
  "custom_time_info": {
    "enable": true,
    "key": "string",
    "time_format": "string",
    "value": "string"
  },
  "demoFields": [
    {
      "content": "string",
      "fieldName": "string",
      "index": 0,
      "isAnalysis": true,
      "type": "string"
    }
  ],
  "demoLabel": "string",
  "demoLog": "string",
  "id": "string",
  "logGroupId": "string",
  "logStreamId": "string",
  "projectId": "string",
  "regex": "string",
  "rule": {
    "param": "string",
    "type": "json"
  },
  "tagFields": [
    {
      "content": "string",
      "fieldName": "string",
      "index": 0,
      "isAnalysis": true,
      "type": "string"
    }
  ],
  "templateName": "string",
  "uploadOriginalLog": true,
  "uploadParseFailedLog": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SVCSTG.ALS.200203",
  "error_msg": "add or update exception"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "LTS.0003",
  "error_msg": "parse_token_failed"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
