# ListSupplementdata

Query a supplementary data instances

- Service: DGC (DGC)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/supplementdata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --endDate
    optional    string    query    Query the end date of the assignment with a 13 digit timestamp.
  --name
    optional    string    query    Supplement data name
  --page
    optional    string    query    The starting page of the pagination list, with a default value of 0. The value range is greater than or equal to 0.
  --size
    optional    string    query    Page return results, specifying the maximum number of records per page. Default value is 10.
  --sort
    optional    string    query    Sort fields, desc, creation time displayed in descending order asc, creation time displayed in ascending order Default value, desc
  --startDate
    optional    string    query    Query the start date of the assignment with a 13 digit timestamp.
  --status
    optional    string    query    status is SUCCESS/RUNNING/CANCLE
  --userName
    optional    string    query    userName
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DGC ListSupplementdata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DGC ListSupplementdata --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endDate": "value",
    "name": "value",
    "page": "value",
    "size": "value",
    "sort": "value",
    "startDate": "value",
    "status": "value",
    "userName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DGC ListSupplementdata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    -
  rows.[N].endDate
    integer    The start date of the assignment is a 13 digit timestamp
  rows.[N].jobList.[N]
    array<string>    The name of the supplementary data assignment may have dependent assignments, so there may be multiple assignments.
  rows.[N].name
    string    Supplement data name
  rows.[N].parallel
    integer    The number of parallel cycles ranges from 1 to 5.
  rows.[N].startDate
    integer    The end date of the assignment is a 13 digit timestamp.
  rows.[N].status
    string    Instance status is SUCCESS,RUNNING,CANCLE
  rows.[N].submittedDate
    integer    Submission time of homework, 13 digit timestamp
  rows.[N].supplement_data_instance_time.days.[N]
    array<string>    Support for discrete days
  rows.[N].supplement_data_instance_time.time_of_day
    string    Time period of the day
  rows.[N].supplement_data_run_time.time_of_day
    string    The daily time period for supplementary data, such as 10:15 to 23:30, represents 10:15-23:30
  rows.[N].supplement_data_run_time.day_of_week
    string    The day of the week can be supplemented with data, such as every Monday and Wednesday from 10:15 to 11:30
  rows.[N].supplement_data_run_time.day_of_month
    string    Which days of each month can data be supplemented, such as the 1st and 3rd of each month, representing: 1, 3
  rows.[N].type
    integer    Trigger the type of supplementary data, with a value range of [0,1]. 0 represents the supplementary data triggered by the homework monitoring interface, and 1 represents the supplementary data triggered by the recovery action
  rows.[N].userName
    string    username
  success
    boolean    Check whether the query is successful, with a value of true or false
  total
    integer    Supplement the number of data instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "string",
  "errorMsg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
