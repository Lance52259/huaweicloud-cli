# UpdateMuteRule

This API is used to modify a silence rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/alert/mute-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --match.[N].[N].key
    required    string    body    Key specified in the metadata for matching.
  --match.[N].[N].operate
    required    string    body    Match mode. EXIST: Exist. REGEX: Regular expression. EQUALS: Equal to.
  --mute_config.starts_at
    required    integer    body    Start time of the silence rule.
  --mute_config.type
    required    string    body    Type of the time for the silence rule to take effect. FIXED: Fixed time. DAILY: Certain time every day. WEEKLY: Certain time every week. MONTHLY: Certain time every month.
  --name
    required    string    body    Rule name. 
    Enter a maximum of 100 characters and do not start or end with an underscore (_). Only letters, digits, and underscores are allowed.
  --create_time
    optional    integer    body    Creation time.
  --desc
    optional    string    body    Rule description.
  --match.[N].[N].value.[N]
    optional    array<string>    body    Value corresponding to the key. If operate is set to EXIST, this parameter is left empty.
  --mute_config.ends_at
    optional    integer    body    End time of the silence rule.
  --mute_config.scope.[N]
    optional    array<integer>    body    When type is set to WEEKLY or MONTHLY, scope cannot be empty.
  --timezone
    optional    string    body    Time zone.
  --update_time
    optional    integer    body    Modification time.
  --user_id
    optional    string    body    User ID.
```

## Examples

1. Run `hcloud AOM UpdateMuteRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateMuteRule/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "create_time": 1,
    "desc": "value",
    "match": [
      {
        "key": "value",
        "operate": "value",
        "value": [
          {}
        ]
      }
    ],
    "mute_config": {
      "ends_at": 1,
      "scope": [
        {}
      ],
      "starts_at": 1,
      "type": "value"
    },
    "name": "value",
    "timezone": "value",
    "update_time": 1,
    "user_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM UpdateMuteRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.08012003",
  "error_msg": "request insertParma probably has error",
  "error_type": "PARAM_INVALID",
  "trace_id": ""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
