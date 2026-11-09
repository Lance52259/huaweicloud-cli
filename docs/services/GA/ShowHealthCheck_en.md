# ShowHealthCheck

This API is used to query details of a health check.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/health-checks/{{health_check_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --health_check_id
    required    string    path    Specifies the health check ID.
```

## Examples

```bash
hcloud GA ShowHealthCheck --cli-profile=profileName --health_check_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  health_check.id
    string    Specifies the health check ID.
  health_check.endpoint_group_id
    string    Specifies the endpoint group ID.
  health_check.protocol
    string    The protocol used by listeners to forward requests.
    Value range: **TCP** and **UDP**
  health_check.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  health_check.port
    integer    Specifies the port used for the health check.
  health_check.interval
    integer    Specifies the health check interval, in seconds.
  health_check.timeout
    integer    Specifies the maximum time required for waiting for a response from the health check, in seconds. It is recommended that you set a value less than that of parameter **interval**.
  health_check.max_retries
    integer    Specifies the maximum number of retries. Specifies the number of consecutive health checks when the health check result of an endpoint changes from **HEALTHY** to **UNHEALTHY**, or from **UNHEALTHY** to **HEALTHY**.
  health_check.created_at
    string    Specifies when the health check was configured.
  health_check.updated_at
    string    Specifies when the health check was updated.
  health_check.domain_id
    string    Specifies the tenant ID.
  health_check.enabled
    boolean    Specifies whether to enable health check.
  health_check.frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  health_check.frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  health_check.frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "health_check": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enabled": true,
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
    "interval": 30,
    "max_retries": 1,
    "port": 3333,
    "protocol": "TCP",
    "status": "ACTIVE",
    "timeout": 30,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
