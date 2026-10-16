# ListSearchHistograms

This QPI is used to obtain the data distribution histogram.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/histograms`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --dataspace_id
    required    string    body    Data space ID.
  --from
    required    integer    body    Query start time.
  --pipe_id
    required    string    body    Data pipeline ID.
  --query
    required    string    body    Query statement.
  --to
    required    integer    body    Query end time.
```

## Examples

1. Run `hcloud SecMaster ListSearchHistograms/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListSearchHistograms/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dataspace_id": "value",
    "from": 1,
    "pipe_id": "value",
    "query": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListSearchHistograms/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  histograms.[N].count
    integer    Number of data records in the current time range.
  histograms.[N].from
    integer    Start time.
  histograms.[N].to
    integer    End time.
  total_count
    integer    Total data records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histograms": [
    {
      "count": 1,
      "from": 1584883694354,
      "to": 1584883694360
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
