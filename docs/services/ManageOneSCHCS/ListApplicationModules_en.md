# ListApplicationModules

Queries the application module list. Pagination query and filtering are supported.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/modules`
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
  --category
    optional    string    query    Indicates the category of an application module.
  --id
    optional    string    query    Indicates the application module ID. Fuzzy query is supported.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 10.
  --name
    optional    string    query    Indicates the name of an application module. Fuzzy search is supported.
  --sort_key
    optional    string    query    Indicates the sorting parameter. The value can be ecs_count (number of servers) or create_time (creation time). By default, sercers are sorted by creation time.
  --sort_order
    optional    string    query    Indicates the sorting order. The value can be desc (descending order) or asc (ascending order). The default value is desc.
  --start
    optional    string    query    Indicates the start position for pagination query. The default value is 0.
  --status
    optional    string    query    Indicates the status of an application module(running,stoped,abnormal,unknown).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplicationModules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplicationModules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "category": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "sort_key": "value",
    "sort_order": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplicationModules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_total": 2,
  "application_modules": [
    {
      "app_id": "2058FBD491E734E1BE3416AEA655966A",
      "category": "",
      "create_time": "1587956000000",
      "description": "",
      "id": "71F92FBB82F33B3FB5E8E88751F38C5B",
      "in_charger": "",
      "in_charger_email": "",
      "in_charger_phone": "",
      "name": "66666666666666",
      "os_user": null,
      "process_restart_command": "",
      "process_start_command": "",
      "process_status_collect_script": "",
      "process_stop_command": "",
      "script_type": null,
      "server_list": [],
      "status": "unknown",
      "version": ""
    },
    {
      "app_id": "2058FBD491E734E1BE3416AEA655966A",
      "category": "",
      "create_time": "1587904861000",
      "description": "",
      "id": "95FB8B488A463EA984C6B3BCB0C84CA6",
      "in_charger": "",
      "in_charger_email": "",
      "in_charger_phone": "-",
      "name": "1111111111",
      "os_user": "nobody",
      "process_restart_command": "",
      "process_start_command": "",
      "process_status_collect_script": "",
      "process_stop_command": "",
      "script_type": "python",
      "server_list": [],
      "status": "unknown",
      "version": ""
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
