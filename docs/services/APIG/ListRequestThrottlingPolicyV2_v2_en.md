# ListRequestThrottlingPolicyV2

This API is used to query all the request throttling policies.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttles`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --id
    optional    string    query    Request throttling policy ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --name
    optional    string    query    Request throttling policy name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name (name) for exact matching.
```

## Examples

1. Run `hcloud APIG ListRequestThrottlingPolicyV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListRequestThrottlingPolicyV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListRequestThrottlingPolicyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 1,
  "throttles": [
    {
      "api_call_limits": 800,
      "app_call_limits": 300,
      "bind_num": 0,
      "create_time": "2020-07-31T08:44:02.205366118Z",
      "enable_adaptive_control": "FALSE",
      "id": "3437448ad06f4e0c91a224183116e965",
      "ip_call_limits": 600,
      "is_inclu_special_throttle": 2,
      "name": "throttle_demo",
      "remark": "Total: 800 calls/second; user: 500 calls/second; app: 300 calls/second; IP address: 600 calls/second",
      "time_interval": 1,
      "time_unit": "SECOND",
      "type": 1,
      "user_call_limits": 500
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
