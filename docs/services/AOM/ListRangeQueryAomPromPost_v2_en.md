# ListRangeQueryAomPromPost

This API is used to query the calculation results of a PromQL expression in a specified period using the POST method.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/aom/api/v1/query_range`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end
    required    string    query    End timestamp (Unix timestamp, in seconds).
  --query
    required    string    query    PromQL expression. For details, see https://prometheus.io/docs/prometheus/latest/querying/basics/.
  --start
    required    string    query    Start timestamp (Unix timestamp, in seconds).
  --step
    required    string    query    Query step (in seconds). The task is executed on the step basis within the specified period.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end": "value",
    "query": "value",
    "start": "value",
    "step": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Response status.
  data
    object    Response data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "result": [
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "000000-0000-0000-0000-0000000",
          "hostID": "c9xxcb-2x6c-4h54-8fcd-f68xx85",
          "nameSpace": "default",
          "nodeIP": "1xx.1xx.0.1xx",
          "nodeName": "sis-xxn-amm"
        },
        "values": [
          [
            1630386780,
            "0"
          ],
          [
            1630388610,
            "0"
          ],
          [
            1630388625,
            "0"
          ]
        ]
      },
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "ec5xxxb-0xx8-4xxx-bxx-9ecxxf",
          "nameSpace": "default",
          "nodeIP": "1xx.168.0.1x",
          "nodeName": "fdx-ibxxst"
        },
        "values": [
          [
            1630388265,
            "0"
          ],
          [
            1630388280,
            "0"
          ],
          [
            1630388295,
            "0"
          ]
        ]
      }
    ],
    "resultType": "matrix"
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error": "param is invalid.",
  "errorType": "bad_param",
  "status": "error"
}
```
### Error response example (HTTP 403)

```json
{
  "error": "auth project_id not pass.",
  "errorType": "auth",
  "status": "error"
}
```
### Error response example (HTTP 422)

```json
{
  "error": "expression can't be executed.",
  "errorType": "excution",
  "status": "error"
}
```
### Error response example (HTTP 503)

```json
{
  "error": "query timed out in query execution.",
  "errorType": "timeout",
  "status": "error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
