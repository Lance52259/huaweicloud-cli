# ShowIterationV4

Viewing Iteration Details

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/iterations/{{iteration_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --iteration_id
    required    integer    path    Identifies a sprint.
```

## Examples

```bash
hcloud ProjectMan ShowIterationV4 --cli-profile=profileName --iteration_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  begin_time
    string    Iteration end time, in the format of year-month-day.
  charts.[N].date
    string    Statistics period
  charts.[N].finished_num
    integer    Complete story work orders.
  charts.[N].iteration_id
    integer    Identifies a sprint.
  charts.[N].project_num_id
    integer    Project ID
  charts.[N].remaining_num
    integer    Number of Uncompleted Stories
  charts.[N].total
    integer    Total number of stories
  closed_total
    integer    Number of Closed Work Orders
  created_time
    string    Iteration Creation Time
  end_time
    string    Iteration start time, in the format of year-month-day.
  have_task
    boolean    Indicates whether a task exists.
  iteration_id
    integer    Identifies a sprint.
  name
    string    Indicates the title of the sprint.
  opened_total
    integer    Number of Open Work Orders
  progress
    string    Progress
  total
    integer    Total Number of Work Orders
  updated_time
    string    Iteration Update Time
  status
    string    Iteration status. The options are as follows: 0: not started; 1: in progress; 2: ended.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2020-07-12",
  "charts": [
    {
      "date": "2020-09-12",
      "finished_num": 1,
      "iteration_id": 3789,
      "project_num_id": 36587463,
      "remaining_num": 3,
      "total": 4
    }
  ],
  "closed_total": 1,
  "created_time": "2020-06-31 09:10:03",
  "end_time": "2020-07-19",
  "have_task": false,
  "iteration_id": 35789,
  "name": "Iteration 1",
  "opened_total": 3,
  "progress": "25%",
  "status": "0",
  "total": 4,
  "updated_time": "2020-06-31 09:10:03"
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
