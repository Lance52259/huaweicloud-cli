# ShowFactorySupplementData

This API is used to query PatchData instances. Pagination query is supported.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/supplement-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workspace ID
  --end_date
    optional    string    query    Query the end date of the job with a 13 digit timestamp
  --name
    optional    string    query    Supplementary data name
  --page
    optional    string    query    The starting page of the paginated list, with a default value of 0. The value range is greater than or equal to 0.
  --size
    optional    string    query    Paging returns results, specifying the maximum number of records per page. Default value is 10
  --sort
    optional    string    query    Sort field, desc represents displaying creation time in descending order, asc represents displaying creation time in ascending order, default value is desc
  --start_date
    optional    string    query    Query the start date of the job with a 13 digit timestamp
  --status
    optional    string    query    Instance status, SUCCESS indicates success, RUNNING indicates running, and CANCLE indicates cancellation
  --user_name
    optional    string    query    user name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowFactorySupplementData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowFactorySupplementData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "name": "value",
    "page": "value",
    "size": "value",
    "sort": "value",
    "start_date": "value",
    "status": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowFactorySupplementData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    success
  rows.[N].end_date
    integer    The start date of the assignment, with a 13 digit timestamp
  rows.[N].job_list.[N]
    array<string>    The name of the supplementary data task may have dependent tasks, so there may be multiple tasks.
  rows.[N].name
    string    Supplementary data name
  rows.[N].parallel
    integer    Number of parallel cycles, value range [1,5]
  rows.[N].start_date
    integer    End date of the job, 13 digit timestamp
  rows.[N].status
    string    Instance Status, SUCCESS, RUNNING, CANCLE.
  rows.[N].submitted_date
    integer    Job submission time, 13 digit timestamp
  rows.[N].supplement_data_instance_time.days.[N]
    array<string>    Supports discrete days
  rows.[N].supplement_data_instance_time.time_of_day
    string    Time period of the day
  rows.[N].supplement_data_run_time.time_of_day
    string    The daily supplementary data period, such as 10:15 to 23:30, representing 10:15 to 23:30
  rows.[N].supplement_data_run_time.day_of_week
    string    The day of the week can be supplemented with data, such as 10:15 to 23:30 every Monday and Wednesday
  rows.[N].supplement_data_run_time.day_of_month
    string    On which day of each month can data be supplemented, such as the 1st and 3rd of each month, which means is 1,3
  rows.[N].type
    integer    The type of triggering supplementary data, with a value range of [0, 1]. 0 represents the supplementary data triggered by the job monitoring interface, and 1 represents the supplementary data triggered by the recovery action
  rows.[N].user_name
    string    User Name
  success
    boolean    Whether the query was successful, with values of true or false
  total
    integer    Number of supplementary data instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "success",
  "rows": [
    "string"
  ],
  "success": true,
  "total": 17
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
