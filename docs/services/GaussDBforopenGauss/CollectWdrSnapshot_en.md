# CollectWdrSnapshot

This API is used to collect a WDR snapshot report.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots/collect`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CollectWdrSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CollectWdrSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "2023-08-02T11:10:31+0800",
    "start_time": "2023-08-01T11:10:31+0800",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss CollectWdrSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
