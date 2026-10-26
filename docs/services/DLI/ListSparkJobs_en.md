# ListSparkJobs

This API is used to obtain the list of batch processing jobs in a queue of a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/batches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_name
    optional    string    query    Parameter explanation: DLI queue name, if left blank, will retrieve all batch jobs under the current Project (not recommended) Example: cluster1
    Constraints and limitations: Match the string of the regular expression '^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'
    Value range: not have
    Default value: not have
  --end
    optional    integer    query    Parameter explanation: Used to query jobs that start before that time point. The time format is Unix timestamp, in milliseconds Example: 156789546456
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: required: false
  --from
    optional    integer    query    Parameter explanation: The index number of the starting batch processing job, starting from 0 by default Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --job-id
    optional    string    query    Parameter explanation: The ID of the batch job Example: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    Constraints and limitations: Match the string of the regular expression '^[A-Fa-f0-9_-]*$'
    Value range: not have
    Default value: not have
  --job_name
    optional    string    query    Parameter explanation: The name of the batch job Example: dli_test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --order
    optional    string    query    Parameter explanation: Specify the sorting method for jobs Example: DURATION DESC
    Constraints and limitations: not have
    Value range: DURATION DESC DURATION ASC CREATE_TIME_DESC CREATE_TIME_ASC
    Default value: not have
  --queue_name
    optional    string    query    Parameter explanation: queue name Example: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    Constraints and limitations: Match the string of the regular expression '^[A-Fa-f0-9_-]*$'
    Value range: not have
    Default value: not have
  --size
    optional    integer    query    Parameter explanation: Query the quantity of batch processing jobs Example: 1
    Constraints and limitations: not have
    Value range: not have
    Default value: 100
  --start
    optional    integer    query    Parameter explanation: Used to query jobs that start after that time point. The time format is Unix timestamp, in milliseconds Example: 156456784655
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --state
    optional    string    query    Parameter explanation: The status of batch processing jobs Example: Success
    Constraints and limitations: not have
    Value range: Starting (batch job is starting) Running (batch job executing task) Dead (batch job has been exited) Success (batch job execution successful) Recovering (batch job is recovering)
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListSparkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListSparkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "end": 1,
    "from": 1,
    "job-id": "value",
    "job_name": "value",
    "order": "value",
    "queue_name": "value",
    "size": 1,
    "start": 1,
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "from": 0,
  "sessions": [
    {
      "appId": "XX",
      "cluster_name": "XX",
      "create_time": 1572260764758,
      "duration": 1185498,
      "id": "XX",
      "kind": "XX",
      "log": [],
      "name": "test",
      "owner": "XX",
      "proxyUser": "XX",
      "queue": "XX",
      "sc_type": "CUSTOMIZED",
      "state": "dead",
      "update_time": 1572261950256
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
