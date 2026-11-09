# ShowProjectWorkHours

Querying Labor Hours by User (Single Project)

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/work-hours`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    body    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    required    integer    body    Offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
  --begin_time
    optional    string    body    Start date of working hours, in the format of year-month-day.
  --end_time
    optional    string    body    End date of working hours, in the format of year-month-day.
  --user_ids.[N]
    optional    array<string>    body    User ID
  --work_hours_dates
    optional    string    body    Labor hour date, separated by commas (,), in the format of year-month-day.
  --work_hours_types
    optional    string    body    Labor hour types separated by commas (,). 21: R&D design; 22: backend development; 23: frontend development (Web); 24: frontend development (applet); 25: frontend development (App); 26: test verification; 27: defect rectification; 28: UI design; 29: Meetings, 30: Public Affairs, 31: Training, 32: Research, 33: Others, 34: Replacement Leave
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ShowProjectWorkHours --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ShowProjectWorkHours --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": "2018-07-04",
    "end_time": "2018-07-05",
    "limit": 100,
    "offset": 1,
    "user_ids": [
      {}
    ],
    "work_hours_dates": "2020-05-02,2020-03-02,2021-09-01",
    "work_hours_types": "21, 22, 23"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ShowProjectWorkHours --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  work_hours.[N].project_name
    string    Project
  work_hours.[N].nick_name
    string    Nickname of the user.
  work_hours.[N].user_id
    string    User ID.
  work_hours.[N].user_name
    string    User Name
  work_hours.[N].work_date
    string    Labor Hour Date
  work_hours.[N].work_hours_num
    string    Labor Hour Cost
  work_hours.[N].summary
    string    Labor Hour Content
  work_hours.[N].work_hours_type_name
    string    Labor Hour Type
  work_hours.[N].issue_id
    integer    Identifies a work item.
  work_hours.[N].issue_type
    string    Type
  work_hours.[N].subject
    string    Indicates the title of the work item.
  work_hours.[N].created_time
    string    Work Item Creation Time
  work_hours.[N].closed_time
    string    Work Item End Time
  work_hours.[N].work_hours_created_time
    string    Work-hours record created time
  work_hours.[N].work_hours_updated_time
    string    Work-hours record updated time
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "work_hours": [
    {
      "closed_time": "2019-12-20",
      "created_time": "2019-12-17",
      "issue_id": 123456,
      "issue_type": "Story",
      "nick_name": "Nickname of the user.",
      "project_name": "Project",
      "subject": "Indicates the title of the work item.",
      "summary": "XXXXX is performed.",
      "user_id": "09d75cdd9a00d44d2f17c01875483f26",
      "user_name": "User Name",
      "work_date": "2020-02-19",
      "work_hours_created_time": "2019-12-17 09:00:00",
      "work_hours_num": "2.0",
      "work_hours_type_name": "Backend Development",
      "work_hours_updated_time": "2019-12-20 15:00:00"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
