# CreateApplicationModule

Create an application module.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/{{application_id}}/modules`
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
  --name
    required    string    body    Indicates the name of application module. The value can contain 1 to 64 characters and cannot start or end with a space. Only letters, digits, hyphens (-), underscores (_), dots (.), and spaces are allowed.
  --category
    optional    string    body    Indicates the category of the module, which can contain 0 to 64 characters.
  --description
    optional    string    body    Indicates the description, which can contain 0 to 256 characters. Angle brackets (<>) are not allowed.
  --in_charger
    optional    string    body    Indicates the incharger name, which can contain 0 to 64 characters. Angle brackets (<>) are not allowed.
  --in_charger_email
    optional    string    body    Indicates the email of incharger, which can contain 0 to 64 characters.
  --in_charger_phone
    optional    string    body    Indicates the phone of incharger, The area code length range is 0 to 10 characters, and the number length range is 0 to 32 characters. The area code and number can be empty (can also be -) or not empty at the same time, but not one is not empty, the other is empty.
  --os_user
    optional    string    body    Indicates the system account, used for process management
  --process_restart_command
    optional    string    body    Indicates the command of restarting process
  --process_start_command
    optional    string    body    Indicates the command of starting process
  --process_status_collect_script
    optional    string    body    Indicates the script content of collecting the running status of process
  --process_status_collect_script_id
    optional    string    body    Indicates the script id of collecting the running status of process
  --process_status_collect_script_params.[N].description
    optional    string    body    desc of the param
  --process_status_collect_script_params.[N].display_name
    optional    string    body    display name of the param
  --process_status_collect_script_params.[N].is_sensitive
    optional    integer    body    Sensitive or insensitive. 0:insensitive,1:sensitive
  --process_status_collect_script_params.[N].param_name
    optional    string    body    name of the param
  --process_status_collect_script_params.[N].param_value
    optional    string    body    value of the param
  --process_status_collect_script_version
    optional    string    body    Indicates the script version of collecting the running status of process
  --process_stop_command
    optional    string    body    Indicates the command of stopping process
  --script_type
    optional    string    body    Indicates the script type
  --server_ids.[N]
    optional    array<string>    body    Indicates the ids of servers in this module
  --version
    optional    string    body    Indicates the version of application module.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateApplicationModule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateApplicationModule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "value",
    "description": "value",
    "in_charger": "value",
    "in_charger_email": "value",
    "in_charger_phone": "value",
    "name": "value",
    "os_user": "value",
    "process_restart_command": "value",
    "process_start_command": "value",
    "process_status_collect_script": "value",
    "process_status_collect_script_id": "value",
    "process_status_collect_script_params": [
      {
        "description": "value",
        "display_name": "value",
        "is_sensitive": 1,
        "param_name": "value",
        "param_value": "value"
      }
    ],
    "process_status_collect_script_version": "value",
    "process_stop_command": "value",
    "script_type": "value",
    "server_ids": [
      {}
    ],
    "version": "value"
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateApplicationModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "module_id": "3F6F9F27A3273A9C952C71AAEAD52BAB"
}
```

## Common Error Codes

No built-in error code data for this service.
