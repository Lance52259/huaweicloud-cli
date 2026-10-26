# ShowApplicationModule

Query application module details.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/modules/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --id
    required    string    path    Indicates the application module ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowApplicationModule --cli-profile=profileName --application_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "2058FBD491E734E1BE3416AEA655966A",
  "create_time": "1587989304000",
  "description": "",
  "id": "772B968994C83542821462FD90215431",
  "in_charger": "",
  "in_charger_email": "",
  "in_charger_phone": "-",
  "name": "ddddd",
  "os_user": "nobody",
  "process_restart_command": "",
  "process_start_command": "",
  "process_status_collect_script": "",
  "process_status_collect_script_id": "",
  "process_status_collect_script_params": [
    {
      "description": "xxx",
      "display_name": "xxx",
      "is_sensitive": 0,
      "param_name": "xxx",
      "param_value": "xxx"
    },
    {
      "description": "xxx",
      "display_name": "xxx",
      "is_sensitive": 0,
      "param_name": "xxx",
      "param_value": "xxx"
    }
  ],
  "process_stop_command": "",
  "script_type": "python",
  "server_list": [],
  "status": "unknown",
  "version": ""
}
```

## Common Error Codes

No built-in error code data for this service.
