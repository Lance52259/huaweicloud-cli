# ShowOverview

Obtaining an Overview of Source Servers

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/sources/overview`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMS ShowOverview --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  waiting
    integer    The number of servers that are in a waiting migration status.
  replicate
    integer    The number of servers that are in a replicating migration status.
  syncing
    integer    The number of servers that are in a synchronizing migration status.
  stopped
    integer    The number of servers that are in a paused migration status.
  deleting
    integer    The number of servers that are in a deleting migration status.
  cutovering
    integer    The number of servers whose paired target servers are being launched.
  unavailable
    integer    The number of servers that fail the environment check.
  stopping
    integer    The number of servers that are in a **stopping** migration status.
  skipping
    integer    The number of servers that are being skipped.
  finished
    integer    The number of servers whose paired target servers have been launched.
  initialize
    integer    The number of servers that are in an initializing migration status.
  error
    integer    Error.
  cloning
    integer    The number of servers whose paired target servers are being cloned.
  unconfigured
    integer    The number of servers that do not have target server configurations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloning": 0,
  "cutovering": 0,
  "deleting": 1,
  "error": 3,
  "finished": 6,
  "initialize": 0,
  "replicate": 0,
  "stopped": 0,
  "stopping": 1,
  "syncing": 0,
  "unavailable": 0,
  "unconfigured": 13,
  "waiting": 0
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
