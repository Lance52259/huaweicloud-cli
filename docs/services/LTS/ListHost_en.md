# ListHost

Querying the Host List

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/lts/host-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filter.host_ip_list.[N]
    optional    array<string>    body    List of host IDs. You can filter host IP addresses in batches based on the host IP address list.
  --filter.host_name_list.[N]
    optional    array<string>    body    List of host names. You can filter hosts in batches based on the host name list.
  --filter.host_status
    optional    string    body    Host status, which can be filtered by host status.
    uninstall: not installed
    running: running
    offline: offline
    error: An exception occurs.
    plugin error: A plug-in error occurs.
    installing: The installation is in progress.
    install-fail: indicates that the installation fails.
    upgrading: The upgrade is in progress.
    upgrading-transient: indicates that the upgrade is in progress.
    upgrade failed: indicates that the upgrade fails.
    upgrade-fail: indicates that the upgrade fails.
    uninstalling: Uninstalling
    uninstalling-transient: uninstalling
    authentication error: indicates that the authentication fails.
  --filter.host_version
    optional    string    body    Host version, which can be filtered by host version.
  --host_id_list.[N]
    optional    array<string>    body    List of host IDs. Batch filtering can be performed based on the host ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": {
      "host_ip_list": [
        {}
      ],
      "host_name_list": [
        {}
      ],
      "host_status": "value",
      "host_version": "value"
    },
    "host_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\"result\":[{\"host_id\":\"dc1dab7e-b045-4e77-bda4-914xxxxxx\",\"host_ip\":\"172.16.xxxx\",\"host_name\":\"ecs-apmtexxxxxx\",\"host_status\":\"xxxxxx\",\"host_type\":\"xxxxx\",\"host_version\":\"5.13.xx.x\",\"update_time\":16372233xxxxx}],\"total\":1}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid host id"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
