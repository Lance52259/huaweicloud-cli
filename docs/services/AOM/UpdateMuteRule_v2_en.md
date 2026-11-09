# UpdateMuteRule

This API is used to modify a silence rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/alert/mute-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM UpdateMuteRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateMuteRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_time": 0,
    "desc": "string",
    "match": [
      {
        "key": "string",
        "operate": "EQUALS",
        "value": [
          {}
        ]
      }
    ],
    "mute_config": {
      "ends_at": 0,
      "scope": [
        {}
      ],
      "starts_at": 0,
      "type": "FIXED"
    },
    "name": "string",
    "timezone": "string",
    "update_time": 0,
    "user_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM UpdateMuteRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
