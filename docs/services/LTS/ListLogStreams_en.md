# ListLogStreams

This interface is used to query LTS log stream information.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/log-streams`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_name
    optional    string    query    Log Group Name
  --log_stream_name
    optional    string    query    Log Stream Name
```

## Examples

```bash
hcloud LTS ListLogStreams --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_streams": [
    {
      "creation_time": 1633600371062,
      "filter_count": 0,
      "log_stream_id": "c4de0538-53e6-41fd-b951-a8669fce58d7",
      "log_stream_name": "lts-topic-test2",
      "tag": {
        "W": "J",
        "_sys_enterprise_project_id": "0"
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0205",
  "error_msg": "The log stream name has been existed"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
