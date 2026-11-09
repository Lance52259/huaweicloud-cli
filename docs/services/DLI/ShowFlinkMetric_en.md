# ShowFlinkMetric

This API is used to query monitoring information about Flink jobs. Monitoring information about multiple Flink jobs can be queried at the same time.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_ids.[N]
    required    array<integer>    body    List of job IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ShowFlinkMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ShowFlinkMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ShowFlinkMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successful.
  message
    string    Message.
  metrics.jobs.[N].job_id
    integer    Job ID.
  metrics.jobs.[N].metrics.sinks.[N].corrupted_records
    integer    Number of dirty data records.
  metrics.jobs.[N].metrics.sinks.[N].name
    string    Name of the source or sink stream.
  metrics.jobs.[N].metrics.sinks.[N].records
    integer    Total number of records.
  metrics.jobs.[N].metrics.sources.[N].corrupted_records
    integer    Number of dirty data records.
  metrics.jobs.[N].metrics.sources.[N].name
    string    Name of the source or sink stream.
  metrics.jobs.[N].metrics.sources.[N].records
    integer    Total number of records.
  metrics.jobs.[N].metrics.total_read_rate
    number    Total read rate.
  metrics.jobs.[N].metrics.total_write_rate
    number    Total write rate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Messages",
  "metrics": {
    "jobs": [
      {
        "job_id": 0,
        "metrics": {
          "sinks": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "sources": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "total_read_rate": 100,
          "total_write_rate": 100
        }
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.16001",
  "error_msg": "The job ID does not exist. Provide an available job ID, which can be obtained from the DLI job list."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
