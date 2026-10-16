# BindDevicePolicy

This API is used by an application to bind a policy to devices in batches on the IoT platform. Currently, the target type can be device or product. When the target type is product, the policy takes effect on all devices under the product.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-policies/{{policy_id}}/bind`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --policy_id
    required    string    path    Policy ID.
  --target_ids.[N]
    required    array<string>    body    ID list of targets bound to the policy.
  --target_type
    required    string    body    **Parameter description**: type of the target bound to the policy.
    **Value**: **device**, **product**, and **app** (the entire resource space).
```

## Examples

1. Run `hcloud IoTDA BindDevicePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA BindDevicePolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "target_ids": [
      {}
    ],
    "target_type": "value"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA BindDevicePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Policy ID.
  target_type
    string    **Parameter description**: type of the target bound to the policy.
    **Value**: **device**, **product**, and **app** (the entire resource space).
  success_targets.[N]
    array<string>    ID list of targets that are successfully
  failure_targets.[N].target_id
    string    ID of the target that fails
  failure_targets.[N].error_code
    string    Error code.
  failure_targets.[N].error_msg
    string    Error details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure_targets": [
    {
      "error_code": "IOTDA.015204",
      "error_msg": "Operation not allowed. The number of policies bound to the target reaches the upper limit (5).",
      "target_id": "64a7ba7ef9cb063d27e16b97_123458"
    }
  ],
  "policy_id": "5c90fa7d3c4e4405e8525079",
  "success_targets": [
    "64a7ba7ef9cb063d27e16b97_123456",
    "64a7ba7ef9cb063d27e16b97_123457"
  ],
  "target_type": "device"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
