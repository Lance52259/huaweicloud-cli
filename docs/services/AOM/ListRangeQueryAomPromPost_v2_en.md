# ListRangeQueryAomPromPost

This API is used to query the calculation results of a PromQL expression in a specified period using the POST method.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/aom/api/v1/query_range`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AOM ListRangeQueryAomPromPost/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
