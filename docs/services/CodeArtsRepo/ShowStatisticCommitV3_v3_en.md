# ShowStatisticCommitV3

Obtains the number of submitted code lines of a specified branch in the code repository on a specified date.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v3/repositories/{{repository_id}}/commit-lines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    Warehouse Short ID
  --begin_date
    required    string    query    Submission start date, in the format of yyyy-MM-dd.
  --end_date
    required    string    query    Submission end date, in the format yyyy-MM-dd. The interval between begin_date and end_date cannot exceed 60 days.
  --ref_name
    required    string    query    Branch Name
```

## Examples

1. Run `hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "begin_date": "value",
    "end_date": "value",
    "ref_name": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.additions
    integer    Number of added lines.
  result.deletions
    integer    Number of rows deleted
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "additions": 9,
    "deletions": 6
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
