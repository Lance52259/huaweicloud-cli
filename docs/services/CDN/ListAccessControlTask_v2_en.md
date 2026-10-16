# ListAccessControlTask

This API is used to query URL blocking or unblocking tasks. To use this API, submit a service ticket.
- A single tenant can call this API 30 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/content/access-control-tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    optional    integer    query    Query end timestamp, in milliseconds. If this parameter is not transferred, the end timestamp is set to three days ago by default. The end timestamp and start timestamp must be specified at the same time and the time span between them cannot exceed seven days.
  --limit
    optional    integer    query    Number of data records queried at a time. Maximum value: **10,000**. Default value: **10**.
  --offset
    optional    integer    query    Offset, which is the distance between a specific data field and the start data field. Default value: **0**.
  --start_time
    optional    integer    query    Query start timestamp, in milliseconds. If this parameter is not transferred, the current time is used by default. The start timestamp and end timestamp must be specified at the same time and the time span between them cannot exceed seven days.
  --status
    optional    string    query    Task status. Possible values: **processing**, **succeed**, and **failed**.
```

## Examples

1. Run `hcloud CDN ListAccessControlTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListAccessControlTask/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value"
  }
}
```

```bash
hcloud CDN ListAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_control_tasks": [
    {
      "action": "unban",
      "create_time": 1652325740318,
      "id": "71xxxxxxxxxxxxxxxxxxxxxxxxxxxxff",
      "status": "succeed",
      "urls": [
        "https://www.example.com/1.txt",
        "http://www.example.com/2.txt"
      ]
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
