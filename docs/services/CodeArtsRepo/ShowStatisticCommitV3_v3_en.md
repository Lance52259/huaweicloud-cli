# ShowStatisticCommitV3

Obtains the number of submitted code lines of a specified branch in the code repository on a specified date.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v3/repositories/{{repository_id}}/commit-lines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
