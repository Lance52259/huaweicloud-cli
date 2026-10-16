# ListSlowLogArchives

get slow log archive list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-archive-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp, milliseconds)
  --start_time
    required    integer    query    start time (Unix timestamp, milliseconds)
  --cur_page
    optional    integer    query    Current page number
  --per_page
    optional    integer    query    page size
```

## Examples

1. Run `hcloud DAS ListSlowLogArchives --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSlowLogArchives --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ListSlowLogArchives --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  archive_list.[N].id
    integer    ID
  archive_list.[N].file_name
    string    file name
  archive_list.[N].log_start_time
    integer    log start time
  archive_list.[N].log_end_time
    integer    log end time
  archive_list.[N].file_size
    integer    file size
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
