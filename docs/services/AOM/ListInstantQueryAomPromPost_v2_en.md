# ListInstantQueryAomPromPost

This API is used to query the calculation result of a PromQL expression at a specified time point using the POST method.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/aom/api/v1/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --query
    required    string    query    PromQL expression. For details, see https://prometheus.io/docs/prometheus/latest/querying/basics/.
  --time
    optional    string    query    Timestamp specified for PromQL calculation (Unix timestamp, in seconds).
```

## Examples

```bash
hcloud AOM ListInstantQueryAomPromPost/v2 --cli-profile=profileName --project_id=value --query=value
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
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "g947xcxh-2xcxc-xxx-xxcd-f6xxx85",
          "nameSpace": "default",
          "nodeIP": "1x6.1xx.0.xxx",
          "nodeName": "sdxx-jxxxgksi-axx"
        },
        "value": [
          16303810036,
          "0"
        ]
      },
      {
        "metric": {
          "__name__": "amm_node_status",
          "clusterId": "00000000-0000-0000-0000-00000000",
          "hostID": "dc1xxxf7e-b095-4e77-bxx-914dhlxxxbf7",
          "nameSpace": "default",
          "nodeIP": "1xx.1xx.0.xxx",
          "nodeName": "sds-jixxxsi-texxt"
        },
        "value": [
          1630381536,
          "0"
        ]
      }
    ],
    "resultType": "vector"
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
