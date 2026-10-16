# ListRangeQueryAomPromGet

This API is used to query the calculation results of a PromQL expression in a specified period using the GET method.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/aom/api/v1/query_range`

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

1. Run `hcloud AOM ListRangeQueryAomPromGet/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListRangeQueryAomPromGet/v2 --skeleton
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
hcloud AOM ListRangeQueryAomPromGet/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
          "__name__": "up",
          "instance": "localhost:9090",
          "job": "prometheus"
        },
        "values": [
          [
            1435781430.781,
            "1"
          ],
          [
            1435781445.781,
            "1"
          ],
          [
            1435781460.781,
            "1"
          ]
        ]
      },
      {
        "metric": {
          "__name__": "up",
          "instance": "localhost:9091",
          "job": "node"
        },
        "values": [
          [
            1435781430.781,
            "0"
          ],
          [
            1435781445.781,
            "0"
          ],
          [
            1435781460.781,
            "1"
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
