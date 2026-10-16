# BatchListRposAndRtos

This API is used to query Recovery Point Objective (RPO) and Recovery Time Objective (RTO).

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-rpo-and-rto`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Request for querying the IDs of RPO and RTO tasks in batches.
```

## Examples

1. Run `hcloud DRS BatchListRposAndRtos/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListRposAndRtos/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchListRposAndRtos/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  count
    integer    Total number.
  results.[N].job_id
    string    Task ID.
  results.[N].rpo_info.check_point
    string    Check point.
  results.[N].rpo_info.delay
    string    Delay.
  results.[N].rpo_info.gtid_set
    string    GTID set.
  results.[N].rpo_info.time
    string    Current time. The format is yyyy-MM-dd HH:mm:ss.
  results.[N].rto_info.check_point
    string    Check point.
  results.[N].rto_info.delay
    string    Delay.
  results.[N].rto_info.gtid_set
    string    GTID set.
  results.[N].rto_info.time
    string    Current time. The format is yyyy-MM-dd HH:mm:ss.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "count": 1,
  "results": [
    {
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "rpo_info": {
        "check_point": "mysql-bin.000514:197",
        "delay": "0",
        "gtid_set": "NA",
        "time": "2020-12-18 15:47:05"
      },
      "rto_info": {
        "check_point": "mysql-bin.000514:197",
        "delay": "0",
        "gtid_set": "NA",
        "time": "2020-12-18 15:47:05"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
