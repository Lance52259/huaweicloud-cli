# UpdateHealthCheck

This API is used to update a health check.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/health-checks/{{health_check_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --health_check_id
    required    string    path    Specifies the health check ID.
  --health_check.enabled
    optional    boolean    body    Specifies whether to enable health check.
  --health_check.interval
    optional    integer    body    Specifies the health check interval, in seconds.
  --health_check.max_retries
    optional    integer    body    Specifies the maximum number of retries. Specifies the number of consecutive health checks when the health check result of an endpoint changes from **HEALTHY** to **UNHEALTHY**, or from **UNHEALTHY** to **HEALTHY**.
  --health_check.port
    optional    integer    body    Specifies the port used for the health check.
  --health_check.protocol
    optional    string    body    The protocol used by listeners to forward requests.
    Value range: **TCP** and **UDP**
  --health_check.timeout
    optional    integer    body    Specifies the timeout duration of the health check, in seconds. It is recommended that you set a value less than that of parameter **interval**.
```

## Examples

1. Run `hcloud GA UpdateHealthCheck --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA UpdateHealthCheck --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "health_check": {
      "enabled": true,
      "interval": 1,
      "max_retries": 1,
      "port": 1,
      "protocol": "value",
      "timeout": 1
    }
  },
  "path": {
    "health_check_id": "value"
  }
}
```

```bash
hcloud GA UpdateHealthCheck --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "health_check": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enabled": false,
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7442",
    "interval": 20,
    "max_retries": 2,
    "port": 3334,
    "protocol": "TCP",
    "status": "ACTIVE",
    "timeout": 20,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
