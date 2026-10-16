# ShowBinlogParse

View binlog overview

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/show`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --file_name
    required    string    body    binlogFile name
  --cur_page
    optional    integer    body    Page number
  --per_page
    optional    integer    body    Number of records per page
```

## Examples

1. Run `hcloud DAS ShowBinlogParse --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowBinlogParse --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cur_page": 1,
    "file_name": "value",
    "per_page": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  event_list.[N].log_name
    string    File name
  event_list.[N].pos
    integer    Location
  event_list.[N].event_type
    string    Event type
  event_list.[N].server_id
    string    Server ID
  event_list.[N].end_log_pos
    integer    End position
  event_list.[N].info
    string    Information
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
