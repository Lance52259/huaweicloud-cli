# ResizePostPaidServer

ECS specifications can be modified, for example, upgrading the vCPUs and memory, to meet service requirements. This API is used to modify ECS specifications.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --resize.flavorRef
    required    string    body    Specifies the flavor ID of the ECS after the modification.
    
    You can view [Querying the Target ECS Flavors to Which a Flavor Can Be Changed to](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_02_0402.html) query the target flavors to which a specified ECS flavor can be changed.
  --dry_run
    optional    boolean    body    Specifies whether to check the request and reset ECS passwords.
    
    - true: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will not be reset. Check items include mandatory parameters, request format, and service restrictions. If the check fails, the system returns an error. If the check result is as expected, the system properly responds.
    - false: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will be reset if the check result is as expected.
    
    The default value is false.
  --resize.cpu_options.hw:cpu_threads
    optional    integer    body    Specifies the number of CPU hyperthreads, which determines whether to enable CPU hyper-threading.
    
    Values: 1 and 2
    
    1: Disable hyper-threading.
    2: Enable hyper-threading.
    The value of this parameter is the hw:cpu_threads value in extra_specs of the flavor. Both hw:cpu_policy and hw:cpu_threads must exist in the target flavor and must be set to dedicated and 2, respectively.
  --resize.mode
    optional    string    body    If the parameter value is withStopServer, the specifications of a running ECS can be modified.
    If the parameter value is withStopServer, the modification process is as follows: The system automatically stops the ECS, modifies ECS specifications, and starts the ECS after the modification is complete.
```

## Examples

1. Run `hcloud ECS ResizePostPaidServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ResizePostPaidServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dry_run": true,
    "resize": {
      "cpu_options": {
        "hw:cpu_threads": 1
      },
      "flavorRef": "value",
      "mode": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS ResizePostPaidServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of an asynchronous request task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
