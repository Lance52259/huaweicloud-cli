# UpdateAlertConfig

Configuring alert config

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/warnalert/alertconfig/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --display_name
    required    string    body    display name of alert config
  --topic_urn
    required    string    body    topic urn
  --warn_config.antiDDoS
    required    boolean    body    DDoS attacks
  --warn_config.back_doors
    optional    boolean    body    Webshells
  --warn_config.bruce_force
    optional    boolean    body    Brute force cracking (system logins, FTP, and DB)
  --warn_config.high_privilege
    optional    boolean    body    Overly high rights of a database process
  --warn_config.remote_login
    optional    boolean    body    Alarms about remote logins
  --warn_config.send_frequency
    optional    integer    body    Possible values:
    - 0:indicates that alarms are sent once a day.
    - 1:indicates that alarms are sent once every half hour.
    
    This parameter is mandatory for the Host Intrusion Detection (HID) service.
  --warn_config.waf
    optional    boolean    body    Reserved
  --warn_config.weak_password
    optional    boolean    body    Weak passwords (system and database)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AntiDDoS UpdateAlertConfig/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS UpdateAlertConfig/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "display_name": "string",
    "topic_urn": "string",
    "warn_config": {
      "antiDDoS": true,
      "back_doors": true,
      "bruce_force": true,
      "high_privilege": true,
      "remote_login": true,
      "send_frequency": 0,
      "waf": true,
      "weak_password": true
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AntiDDoS UpdateAlertConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Internal error code
  error_msg
    string    Internal error description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "10000000",
  "error_msg": "Ok",
  "task_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
