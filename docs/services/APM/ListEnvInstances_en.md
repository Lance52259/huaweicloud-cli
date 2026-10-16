# ListEnvInstances

This API is used to obtain the instance information.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/mainview/get-env-instance-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --env_id
    required    integer    body    Environment ID.
  --page
    required    integer    body    Current page number.
  --keyword
    optional    string    body    Keyword.
  --page_size
    optional    integer    body    Number of records on each page.
  --return_count
    optional    boolean    body    Whether to return the counting result.
  --status
    optional    integer    body    Instance status.
```

## Examples

1. Run `hcloud APM ListEnvInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListEnvInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "env_id": 1,
    "keyword": "value",
    "page": 1,
    "page_size": 1,
    "return_count": true,
    "status": 1
  }
}
```

```bash
hcloud APM ListEnvInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disable_count": 0,
  "instance_info_list": [
    {
      "agent_version": "2.2.8",
      "host_name": "apm2-apm-pu-task-6b5bbfc84d-rxlhr",
      "instance_id": 15,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "172.16.3.39",
      "last_heartbeat": 1666682386000,
      "last_modify_time": 0,
      "register_time": 1666664387000
    },
    {
      "agent_version": "2.2.8",
      "host_name": "apm2-apm-pu-task-6b5bbfc84d-gtrrs",
      "instance_id": 16,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "172.16.3.7",
      "last_heartbeat": 1666682377000,
      "last_modify_time": 0,
      "register_time": 1666664436000
    }
  ],
  "offline_count": 0,
  "online_count": 0,
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
