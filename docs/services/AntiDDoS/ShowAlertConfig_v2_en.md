# ShowAlertConfig

Querying alert config

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/warnalert/alertconfig/query`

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
hcloud AntiDDoS ShowAlertConfig/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topic_urn
    string    topic urn
  display_name
    string    display name of alert config
  warn_config.antiDDoS
    boolean    DDoS attacks
  warn_config.back_doors
    boolean    Webshells
  warn_config.bruce_force
    boolean    Brute force cracking (system logins, FTP, and DB)
  warn_config.high_privilege
    boolean    Overly high rights of a database process
  warn_config.remote_login
    boolean    Alarms about remote logins
  warn_config.send_frequency
    integer    Possible values:
    - 0:indicates that alarms are sent once a day.
    - 1:indicates that alarms are sent once every half hour.
    
    This parameter is mandatory for the Host Intrusion Detection (HID) service.
  warn_config.waf
    boolean    Reserved
  warn_config.weak_password
    boolean    Weak passwords (system and database)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "display_name": null,
  "topic_urn": null,
  "warn_config": {
    "antiDDoS": false,
    "back_doors": false,
    "bruce_force": false,
    "high_privilege": false,
    "remote_login": false,
    "send_frequency": 0,
    "waf": false,
    "weak_password": false
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
