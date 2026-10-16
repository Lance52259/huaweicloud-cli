# ShowStatisticalData

Obtaining Warehouse Statistics

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}/statistic-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_uuid
    required    string    path    Specifies the repository ID.
```

## Examples

```bash
hcloud CodeArtsRepo ShowStatisticalData/v3 --cli-profile=profileName --repository_uuid=value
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
  result.repoName
    string    Repository name.
  result.commitCount
    integer    Number of the commit times
  result.repoSize
    string    Repository capacity
  result.lastCommitTime
    string    Last Submission Time
  result.codeLines
    integer    Indicates the number of code lines.
  result.branchCount
    integer    Number of Branches
  result.archiveUrl
    string    Code Repository Download Address
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "archiveUrl": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/v1/codehub/repository/2111663431/archive",
    "branchCount": "222",
    "codeLines": "368965",
    "commitCount": "111",
    "lastCommitTime": "2020-01-01 11:11:11",
    "repoName": "repoName",
    "repoSize": "0.26 MB"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
