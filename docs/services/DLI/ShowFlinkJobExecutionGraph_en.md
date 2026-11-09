# ShowFlinkJobExecutionGraph

This API is used to query the execution plan of a Flink job.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/streaming/jobs/{{job_id}}/execute-graph`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    integer    path    Job ID.
```

## Examples

```bash
hcloud DLI ShowFlinkJobExecutionGraph --cli-profile=profileName --project_id=value --job_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  execute_graph.duration
    integer    Running duration of a job.
  execute_graph.end-time
    integer    Time when a job is stopped.
  execute_graph.isStoppable
    boolean    Whether a job can be stopped.
  execute_graph.jid
    string    ID of a Flink job.
  execute_graph.name
    string    Name of a Flink job.
  execute_graph.start-time
    integer    Time when a job is started.
  execute_graph.state
    string    Execution status of a job.
  is_success
    string    Whether the request is successful.
  message
    string    Message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "execute_graph": {
    "duration": 516274,
    "end-time": -1,
    "isStoppable": false,
    "jid": "4e966f43f2c90b0e1bf3188ecf55504b",
    "jmx-metric-port": -1,
    "name": "",
    "now": 1578905004710,
    "plan": {
      "jid": "4e966f43f2c90b0e1bf3188ecf55504b",
      "name": "",
      "nodes": [
        {
          "description": "Sink: AUDI_CHEAPER_THAN_30W",
          "id": "15262ed2e480542a546ce9514170c8bf",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "c9235a26195589826000b27f7d761f13",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Map -\u0026gt; where: (AND(LIKE(CAR_BRAND, _UTF-16LE'audi%'), \u0026lt;(CAR_PRICE, 30))), select: (CAR_ID, CAR_OWNER, CAR_BRAND, CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "c9235a26195589826000b27f7d761f13",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "bc764cd8ddf7a0cff126f51c16239658",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: DIS_128_CAR_INFOS",
          "id": "bc764cd8ddf7a0cff126f51c16239658",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Sink: CAR_INFO_DATA",
          "id": "6a739966c5220e4a0f256fe41d02793b",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: Custom Source -\u0026gt; select: (_UTF-16LE'1' AS CAR_ID, _UTF-16LE'lilei' AS CAR_OWNER, _UTF-16LE'bmw320i' AS CAR_BRAND, 28 AS CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Sink: CAR_INFO_DATA",
          "id": "ac1799ab18d143a12ca3550fb1dfc3a5",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "2963852293169ba90d9d1e7d6308db5c",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: Custom Source -\u0026gt; select: (_UTF-16LE'2' AS CAR_ID, _UTF-16LE'hanmeimei' AS CAR_OWNER, _UTF-16LE'audia4' AS CAR_BRAND, 27 AS CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "2963852293169ba90d9d1e7d6308db5c",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        }
      ]
    },
    "start-time": 1578904488436,
    "state": "RUNNING",
    "status-counts": {
      "CANCELED": 0,
      "CANCELING": 0,
      "CREATED": 0,
      "DEPLOYING": 0,
      "FAILED": 0,
      "FINISHED": 4,
      "RECONCILING": 0,
      "RUNNING": 3,
      "SCHEDULED": 0
    },
    "timestamps": {
      "CANCELED": 0,
      "CANCELLING": 0,
      "CREATED": 1578904488436,
      "FAILED": 0,
      "FAILING": 0,
      "FINISHED": 0,
      "RECONCILING": 0,
      "RESTARTING": 0,
      "RUNNING": 1578904488665,
      "SUSPENDED": 0,
      "SUSPENDING": 0
    },
    "vertices": [
      {
        "backpressure-level": "ok",
        "duration": 499580,
        "end-time": -1,
        "id": "bc764cd8ddf7a0cff126f51c16239658",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 50,
          "write-records-complete": true
        },
        "name": "Source: DIS_128_CAR_INFOS",
        "parallelism": 1,
        "start-time": 1578904505130,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 871,
        "end-time": 1578904506009,
        "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 1,
          "write-records-complete": true
        },
        "name": "Source: Custom Source -\u003e select: (_UTF-16LE'1' AS CAR_ID, _UTF-16LE'lilei' AS CAR_OWNER, _UTF-16LE'bmw320i' AS CAR_BRAND, 28 AS CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "parallelism": 1,
        "start-time": 1578904505138,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 877,
        "end-time": 1578904506017,
        "id": "2963852293169ba90d9d1e7d6308db5c",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 1,
          "write-records-complete": true
        },
        "name": "Source: Custom Source -\u003e select: (_UTF-16LE'2' AS CAR_ID, _UTF-16LE'hanmeimei' AS CAR_OWNER, _UTF-16LE'audia4' AS CAR_BRAND, 27 AS CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "start-time": 1578904505140,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "backpressure-level": "ok",
        "duration": 499569,
        "end-time": -1,
        "id": "c9235a26195589826000b27f7d761f13",
        "metrics": {
          "read-bytes": 1495,
          "read-bytes-complete": true,
          "read-records": 50,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 49,
          "write-records-complete": true
        },
        "name": "Map -\u003e where: (AND(LIKE(CAR_BRAND, _UTF-16LE'audi%'), \u003c(CAR_PRICE, 30))), select: (CAR_ID, CAR_OWNER, CAR_BRAND, CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "parallelism": 1,
        "start-time": 1578904505141,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "backpressure-level": "ok",
        "duration": 499434,
        "end-time": -1,
        "id": "15262ed2e480542a546ce9514170c8bf",
        "metrics": {
          "read-bytes": 2695,
          "read-bytes-complete": true,
          "read-records": 49,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: AUDI_CHEAPER_THAN_30W",
        "parallelism": 1,
        "start-time": 1578904505276,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 1566,
        "end-time": 1578904506843,
        "id": "6a739966c5220e4a0f256fe41d02793b",
        "metrics": {
          "read-bytes": 56,
          "read-bytes-complete": true,
          "read-records": 1,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: CAR_INFO_DATA",
        "parallelism": 1,
        "start-time": 1578904505277,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 1432,
        "end-time": 1578904506711,
        "id": "ac1799ab18d143a12ca3550fb1dfc3a5",
        "metrics": {
          "read-bytes": 59,
          "read-bytes-complete": true,
          "read-records": 1,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: CAR_INFO_DATA",
        "parallelism": 1,
        "start-time": 1578904505279,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      }
    ]
  },
  "is_success": "true",
  "message": "Job execution plan queried."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.14001",
  "error_msg": "The job execution graph does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
