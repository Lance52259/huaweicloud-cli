# ShowTopSlowLog

get Top slow logs

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tenant-panel/get-top-slow-log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    query    end time (Unix timestamp, milliseconds)
  --num
    required    integer    query    TOP count
  --start_at
    required    integer    query    start time (Unix timestamp, milliseconds)
```

## Examples

```bash
hcloud DAS ShowTopSlowLog --cli-profile=profileName --project_id=value --end_at=1 --num=1 --start_at=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  top_slow_log_list.[N].instance_id
    string    Instance ID
  top_slow_log_list.[N].instance_name
    string    instance name
  top_slow_log_list.[N].slow_log_num
    integer    slow SQL count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
