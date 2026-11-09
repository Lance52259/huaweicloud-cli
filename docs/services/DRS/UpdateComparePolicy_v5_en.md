# UpdateComparePolicy

This API is used to modify the periodic comparison policy. This function is available only for MySQL-to-MySQL, MySQL-to-GaussDB(for MySQL), MySQL-to-GaussDB(DWS) and GaussDB(for MySQL)-to-MySQL synchronization tasks, MySQL-to-MySQL and MySQL-to-GaussDB(for MySQL) migration tasks, and MySQL-to-MySQL, MySQL-to-GaussDB(for MySQL), GaussDB(for MySQL)-to-GaussDB(for MySQL), DDM-to-DDM, and DDS-to-DDS disaster recovery tasks.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/jobs/{{job_id}}/compare-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --action
    required    string    body    Whether to enable the comparison policy. The values can be **open** and **close**.
  --begin_time
    optional    string    body    Start time of the comparison policy. The value is UTC time in the 24-hour format of HH:mm:ss. For example, 00:00:00 indicates 00:00:00 UTC time and 08:00:00 Beijing time (UTC+08:00).
  --compare_policy
    optional    string    body    Comparison policy.
    - normal: common comparison.
    - manyToOne: many-to-one comparison.
  --compare_type.[N]
    optional    array<string>    body    Comparison type.
    - object_comparison: Object comparison.
    - lines: Row comparison.
    - account: Account-level comparison.
  --end_time
    optional    string    body    End time of the comparison policy. The value is UTC time in the 24-hour format of HH:mm:ss. For example, 04:00:00 indicates 04:00:00 UTC time and 12:00:00 Beijing time (UTC+08:00).
  --interval_hour
    optional    integer    body    Interval at which the comparison is performed. This parameter is required when the comparison is performed by hour. The unit is hour.
  --period
    optional    string    body    Comparison policy period.
    - Weekly comparison: The format is * * 1,3,5, where 1, 3, 5 indicates Monday, Wednesday, and Friday, respectively. Set this parameter based on the site requirements.
    - Daily comparison: The value is fixed at * * 1,2,3,4,5,6,7.
    - Hourly comparison: The value is fixed at * * 1,2,3,4,5,6,7.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateComparePolicy/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateComparePolicy/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "begin_time": "00:00:00",
    "compare_policy": "string",
    "compare_type": [
      {}
    ],
    "end_time": "04:00:00",
    "interval_hour": 0,
    "period": "* * 1,2,3,4,5,6,7"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateComparePolicy/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
