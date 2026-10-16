# UpdateStructTemplate

This interface is used to modify the structured configuration of a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/lts/struct/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    required    string    body    Sample Log
  --demo_fields.[N].type
    required    string    body    Field data type, for example, string, long, and float.
  --log_group_id
    required    string    body    Log group ID
  --log_stream_id
    required    string    body    Log stream ID
  --parse_type
    required    string    body    Structured approach
  --project_id
    required    string    body    project ID
  --tag_fields.[N].fieldName
    required    string    body    Field Name
  --tag_fields.[N].type
    required    string    body    Field data type, for example, string, long, and float.
  --demo_fields.[N].content
    optional    string    body    Field Content
  --demo_fields.[N].fieldName
    optional    string    body    Field Name
  --demo_fields.[N].index
    optional    integer    body    code
  --demo_fields.[N].isAnalysis
    optional    boolean    body    Structured approach
  --demo_fields.[N].userDefinedName
    optional    string    body    User-defined alias (add as required in JSON mode)
  --layers
    optional    integer    body    Specifies the number of parsing layers. This parameter is mandatory when parse_type is set to JSON. Currently, the value is fixed to 3.
  --log_format
    optional    string    body    Nginx log format template, which is mandatory when parse_type is set to Nginx.
  --regex_rules
    optional    string    body    Rule for extracting regex. This parameter is mandatory when parse_type is set to custom_regex.
  --rule.param
    optional    string    body    Indicates the name of the system iton template.
  --rule.type
    optional    string    body    Built-in system template type.
  --tag_fields.[N].content
    optional    string    body    content
  --tag_fields.[N].isAnalysis
    optional    boolean    body    Whether to enable fast analysis
  --tokenizer
    optional    string    body    This parameter is mandatory when parse_type is set to split. It is a separator or word separator.
```

## Examples

1. Run `hcloud LTS UpdateStructTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateStructTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "demo_fields": [
      {
        "content": "value",
        "fieldName": "value",
        "index": 1,
        "isAnalysis": true,
        "type": "value",
        "userDefinedName": "value"
      }
    ],
    "layers": 1,
    "log_format": "value",
    "log_group_id": "value",
    "log_stream_id": "value",
    "parse_type": "value",
    "project_id": "value",
    "regex_rules": "value",
    "rule": {
      "param": "value",
      "type": "value"
    },
    "tag_fields": [
      {
        "content": "value",
        "fieldName": "value",
        "isAnalysis": true,
        "type": "value"
      }
    ],
    "tokenizer": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateStructTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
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
