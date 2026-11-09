# CreateFactorySupplementDataInstance

This API is used to create a PatchData instance.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/supplement-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    The space ID of the current job
  --end_date
    required    string    body    End time of data supplementation
  --job_name
    required    string    body    Job Name
  --name
    required    string    body    Supplementary Data Instance Name
  --parallel
    required    integer    body    Number of parallel cycles
  --start_date
    required    string    body    Start time of data supplementation
  --depend_jobs.[N].job_name
    optional    string    body    Dependent Job Name
  --depend_jobs.[N].workspace_id
    optional    string    body    The spatial ID of the dependent job name
  --force
    optional    string    body    Is there a mandatory data replenishment when the current instance is running
  --is_day_granularity
    optional    boolean    body    Whether to supplement data by day granularity
  --is_stop_when_fail
    optional    boolean    body    Does the job stop when it fails
  --priority
    optional    integer    body    Priority
  --reverse_order
    optional    integer    body    Run in reverse chronological order
  --supplement_data_instance_time.days.[N]
    optional    array<string>    body    Discrete Days
  --supplement_data_instance_time.time_of_day
    optional    string    body    Specify the time period in the day
  --supplement_data_run_time.day_of_month
    optional    string    body    On which day of each month can data be supplemented, such as the 1st and 3rd of each month, which means is 1,3
  --supplement_data_run_time.day_of_week
    optional    string    body    The day of the week can be supplemented with data, such as 10:15 to 23:30 every Monday and Wednesday.
  --supplement_data_run_time.time_of_day
    optional    string    body    The daily supplementary data period, such as 10:15 to 23:30, representing 10:15 to 23:30
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "depend_jobs": [
      {
        "job_name": "Job_DLI_TEST",
        "workspace_id": "0aa37090b4dc4ee8abd0cec3d3117a90"
      }
    ],
    "end_date": "2023-09-05T23:59:59 +08",
    "force": true,
    "is_day_granularity": true,
    "is_stop_when_fail": true,
    "job_name": "job_0087",
    "name": "P_job_4230_20230905_1549471",
    "parallel": 1,
    "priority": 2,
    "reverse_order": 0,
    "start_date": "2023-09-05T00:00:00 +08",
    "supplement_data_instance_time": {
      "days": [
        {}
      ],
      "time_of_day": "00:00-23:59"
    },
    "supplement_data_run_time": {
      "day_of_month": "string",
      "day_of_week": "string",
      "time_of_day": "01:03-02:00"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateFactorySupplementDataInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
