# CollectWdrSnapshot

This API is used to collect a WDR snapshot report.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots/collect`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --end_time
    required    string    body    **Definition**：
    Snapshot end time. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --start_time
    required    string    body    **Definition**：
    Snapshot start time. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --wdr_type.[N]
    required    array<string>    body    **Definition**：
    Collection type, which can be instance-level or component-level.
    **Constraints**：
    For the instance level, enter cluster. For the component level, enter the component ID. The two collection types cannot be specified at the same time.
```

## Examples

1. Run `hcloud GaussDBforopenGauss CollectWdrSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CollectWdrSnapshot --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": "value",
    "start_time": "value",
    "wdr_type": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CollectWdrSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**：
    Job ID.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "56c196275a9a59f6c4c047414d64a5a7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
