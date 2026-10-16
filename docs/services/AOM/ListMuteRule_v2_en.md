# ListMuteRule

This API is used to obtain the silence rule list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alert/mute-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AOM ListMuteRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].create_time
    integer    Creation time.
  [N].desc
    string    Rule description.
  [N].match.[N].[N].key
    string    Key specified in the metadata for matching.
  [N].match.[N].[N].operate
    string    Match mode. EXIST: Exist. REGEX: Regular expression. EQUALS: Equal to.
  [N].match.[N].[N].value.[N]
    array<string>    Value corresponding to the key. If operate is set to EXIST, this parameter is left empty.
  [N].mute_config.ends_at
    integer    End time of the silence rule.
  [N].mute_config.scope.[N]
    array<integer>    When type is set to WEEKLY or MONTHLY, scope cannot be empty.
  [N].mute_config.starts_at
    integer    Start time of the silence rule.
  [N].mute_config.type
    string    Type of the time for the silence rule to take effect. FIXED: Fixed time. DAILY: Certain time every day. WEEKLY: Certain time every week. MONTHLY: Certain time every month.
  [N].name
    string    Rule name. 
    Enter a maximum of 100 characters and do not start or end with an underscore (_). Only letters, digits, and underscores are allowed.
  [N].timezone
    string    Time zone.
  [N].update_time
    integer    Modification time.
  [N].user_id
    string    User ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "create_time": 1668147671966,
    "desc": "",
    "match": [
      [
        {
          "key": "event_severity",
          "operate": "EQUALS",
          "value": [
            "Info"
          ]
        }
      ]
    ],
    "mute_config": {
      "ends_at": 86399,
      "scope": [],
      "starts_at": 0,
      "type": "DAILY"
    },
    "name": "32255",
    "timezone": "xxx",
    "update_time": 1668147671966,
    "user_id": "2a473356cca5487f8373be891bffc1cf"
  }
]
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
