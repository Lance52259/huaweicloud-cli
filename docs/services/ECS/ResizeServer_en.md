# ResizeServer

This API is used to modify ECS specifications.

The V1.1 API supports all functions (see Modifying the Specifications of an ECS (Pay-per-Use)) provided by the V1 API. Additionally, the V1.1 API supports the modification of yearly/monthly ECSs.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1.1/{{project_id}}/cloudservers/{{server_id}}/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --resize.flavorRef
    required    string    body    Specifies the flavor ID of the ECS after the modification.
    
    You can view [Querying the Target ECS Flavors to Which a Flavor Can Be Changed](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_02_0402.html) to query the target flavors to which a specified ECS flavor can be changed.
    
    NOTE:
    Modifications between the same flavor are not supported.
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
  --resize.dedicated_host_id
    optional    string    body    Specifies the new DeH ID, which is applicable only to the ECSs on DeHs.
  --resize.extendparam.isAutoPay
    optional    string    body    Specifies whether the order is automatically or manually paid.
    
    true: The order will be automatically paid.
    false: The order must be manually paid.
    NOTE:
    This parameter is valid only for yearly/monthly ECSs. When this parameter is left blank, the order must be manually paid by default.
  --resize.mode
    optional    string    body    If the parameter value is withStopServer, the specifications of a running ECS can be modified.
    If the parameter value is withStopServer, the modification process is as follows: The system automatically stops the ECS, modifies ECS specifications, and starts the ECS after the modification is complete.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ResizeServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ResizeServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": false,
    "resize": {
      "cpu_options": {
        "hw:cpu_threads": 1
      },
      "dedicated_host_id": "459a2b9d-804a-4745-ab19-a113bb1b6666",
      "extendparam": {
        "isAutoPay": "true"
      },
      "flavorRef": "c3.15xlarge.2",
      "mode": "string"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ResizeServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Specifies the order ID. This parameter is returned when you modify the specifications of a yearly/monthly ECS.
  job_id
    string    Specifies the task ID. This parameter is returned when you modify the specifications of a pay-per-use ECS.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS1711152257C60TL"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
