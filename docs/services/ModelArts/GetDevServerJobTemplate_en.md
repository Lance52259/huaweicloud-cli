# GetDevServerJobTemplate

This API is used to obtain the details of a specified Lite Server job template. It is used when you need to view the detailed configurations of a specified job template to learn about the parameter settings and usage description. After the query, the API returns the details of the specified template, including the template ID, name, description, and configuration parameters. If the target template does not exist, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/jobs/templates/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server task template ID.
    **Constraints**: The value can contain 1 to 64 characters. Letters, digits, and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetDevServerJobTemplate --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Template ID.
  name
    string    Template name.
  description
    string    Template description.
  cmd
    string    Image execution command.
  swr_path
    string    Task image.
  resources
    string    Task specifications.
  volumes
    string    Volume.
  volumes_mount
    string    Volume mounting.
  flavor_type
    string    **Definition**: Flavor type.
    **Range**: **ASCEND_SNT9B**, **ASCEND_SNT9C**, and **ASCEND_GENERIC**.
  timeout
    string    Timeout interval of a task.
  check_interval
    string    Task polling period.
  type
    string    **Definition**: Task type.
    **Range**: **LOG_COLLECT**, **COMMON**, and others.
  status
    string    **Definition**: Template status.
    **Range**: **ACTIVE**.
  params.[N].name
    string    Name.
  params.[N].description
    string    Description.
  params.[N].value
    string    Value.
  params.[N].visible
    string    **Definition**: Specifies whether to display on the console.
    **Range**: **true** or **false**.
  params.[N].regex
    string    Regular expression verification.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_interval": "10",
  "cmd": "/root/script/start_system_config.sh",
  "flavor_type": "ASCEND_GENERIC",
  "id": "2b087a09-e90d-414c-9b15-ffec45e400e9",
  "params": [
    {
      "description": "Configure the RoCE network uplink ports properly and set up the parameter plane network with correct IP addresses, subnet masks, and gateways.",
      "name": "JOB_ITEM_RDMA_CONFIG",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "Parameter Plane Network Configuration",
      "visible": "true"
    },
    {
      "description": "Detect and fix security vulnerabilities in the HCE2.0 system.",
      "name": "JOB_ITEM_SYSTEM_FIX",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "System Bug Fixes",
      "visible": "true"
    },
    {
      "description": "Timeout of RDMA_CONFIG job item",
      "name": "TIMEOUT_RDMA_CONFIG",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "300",
      "visible": "false"
    },
    {
      "description": "Timeout of SYSTEM_FIX job item",
      "name": "TIMEOUT_SYSTEM_FIX",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "300",
      "visible": "false"
    }
  ],
  "resources": "{\"limits\":{\"cpu\":\"250m\",\"memory\":\"512Mi\"},\"requests\":{\"cpu\":\"250m\",\"memory\":\"512Mi\"}}",
  "status": "ACTIVE",
  "swr_path": "swr.cn-north-7.myhuaweicloud.com/atelier/aiserver_service_aarch64:ai_server-py_3.11-hce_2.0.2506-aarch64-20251020164959-113183f",
  "timeout": "300",
  "type": "ASCEND_SYSTEM_CONFIG",
  "volumes": "[{\"hostPath\":{\"path\":\"/tmp\"},\"name\":\"tmp\"}]",
  "volumes_mount": "[{\"mountPath\":\"/tmp\",\"name\":\"tmp\"}]"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
