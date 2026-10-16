# ShowServerStatus

This API is used to query the server overview, server startup status, and server operating status.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CloudDC ShowServerStatus --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server_status.total.count
    integer    Quantity.
  server_status.total.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.ok.count
    integer    Quantity.
  server_status.ok.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.warning.count
    integer    Quantity.
  server_status.warning.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.unknown.count
    integer    Quantity.
  server_status.unknown.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.critical.count
    integer    Quantity.
  server_status.critical.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.health.count
    integer    Quantity.
  server_status.health.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.unHealth.count
    integer    Quantity.
  server_status.unHealth.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_status.isolation.count
    integer    Quantity.
  server_status.isolation.dc_stats.{*}
    integer    Mapping between data center names and quantities.
  server_power_status.on
    integer    The number of servers in the power-on state.
  server_power_status.off
    integer    The number of servers in the power-off state.
  server_power_status.unknown
    integer    The number of server power supplies in the unknown state.
  server_manage_state
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_manage_state": {},
  "server_power_status": {
    "off": 0,
    "on": 0,
    "unknown": 0
  },
  "server_status": {
    "critical": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "health": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "isolation": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "ok": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "total": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "unHealth": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "unknown": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "warning": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
