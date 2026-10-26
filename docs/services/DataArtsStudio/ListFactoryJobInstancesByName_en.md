# ListFactoryJobInstancesByName

This API is used to query the instances of a job based on the job name.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/jobs/{{job_name}}/instances/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --job_name
    required    string    path    job name
  --force_success
    optional    boolean    query    Used when status is success, true will filter out job instances that are forced to succeed. Default value is false
  --ignore_success
    optional    boolean    query    Used when status is successful, true will filter out failed job instances and ignore them. Default value is false
  --instance_type
    optional    string    query    Job scheduling method:
    -0: Normal scheduling
    -2: Manual scheduling
    -5: Supplementary data
    -6: Sub job scheduling
    -7: Single scheduling
  --limit
    optional    integer    query    Return results in pages, specifying the maximum number of records per page.
    Range[1,1000]
    Default value: 10
  --max_plan_time
    optional    integer    query    Return job instances with a scheduled execution time less than max_plan_time, in milliseconds and milliseconds. Default is set to current time
  --min_plan_time
    optional    integer    query    Return job instances with a scheduled execution time greater than min_plan_time, in milliseconds and milliseconds. The default setting is 0 o'clock on the query day, and the query can be supported for up to one month.
  --offset
    optional    integer    query    The starting page of paging, the default value is 0. The value range is greater than or equal to 0.
  --status
    optional    string    query    Instance running status:
    - waiting：waiting
    - running：running
    - success：success
    - fail： fail
    - running-exception：running-exception
    - pause： pause
    - manual-stop：manual-stop
    - skip-by-depend：skip
    - freeze：freeze
    Default query all
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryJobInstancesByName --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryJobInstancesByName --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "force_success": true,
    "ignore_success": true,
    "instance_type": "value",
    "limit": 1,
    "max_plan_time": 1,
    "min_plan_time": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryJobInstancesByName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records
  instances.[N].job_name
    string    Assignment name. If you want to query the instance list of a specified batch job, jobName is the batch job name. If you want to query the sub jobs associated with a node under a real-time job, the jobName format is [real-time job name] _ [node name].
  instances.[N].status
    string    Instance running status：
    - waiting：waiting
    - running：running
    - success：success
    - fail： fail
    - running-exception：running-exception
    - pause： pause
    - manual-stop：manual-stop
    - skip-by-depend：skip
    - freeze：freeze
  instances.[N].job_instance_name
    string    The instance name recorded in the runtime log of the job instance, not the name defined by the job
  instances.[N].plan_time
    integer    Task instance scheduled execution time
  instances.[N].start_time
    integer    Actual start time of homework instance execution
  instances.[N].end_time
    integer    Actual execution end time of homework instance
  instances.[N].execute_time
    integer    Execution time, in milliseconds
  instances.[N].instance_id
    integer    instance id
  instances.[N].instance_type
    integer    Assignment instance type
  instances.[N].submit_time
    integer    Job submission run time
  instances.[N].job_id
    integer    job id
  instances.[N].version
    integer    Job instance version
  instances.[N].force_success
    boolean    Job instance status is filtered to forced success
  instances.[N].ignore_success
    boolean    Job instance status is filtered to ignore failure
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "end_time": 1551671598000,
      "execute_time": 3,
      "force_success": false,
      "ignore_success": false,
      "instance_id": 34765,
      "instance_type": 2,
      "job_id": 608627,
      "job_instance_name": "job_3607",
      "job_name": "job_batch",
      "plan_time": 1551671580000,
      "start_time": 1551671580000,
      "status": "success",
      "submit_time": 1550910278706,
      "version": 1
    },
    {
      "end_time": 1551671538000,
      "execute_time": 3,
      "force_success": false,
      "ignore_success": false,
      "instance_id": 34764,
      "instance_type": 5,
      "job_id": 608627,
      "job_instance_name": "job_3607",
      "job_name": "job_batch",
      "plan_time": 1551671520000,
      "start_time": 1551671521000,
      "status": "success",
      "submit_time": 1550910278706,
      "version": 1
    }
  ],
  "total": 47
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.0100",
  "error_msg": "The job does not exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
