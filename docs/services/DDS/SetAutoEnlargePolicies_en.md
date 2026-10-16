# SetAutoEnlargePolicies

Setting the Automatic Disk Capacity Expansion Policy。

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/auto-enlarge-volume-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policies.[N].instance_id
    required    string    body    Specifies the instance ID.
  --policies.[N].size
    optional    integer    body    The maximum expansion limit, which means that automatic expansion will no longer be triggered once it reaches the upper limit. When the instance specification is less than 8U, the automatic expansion limit is 5000GB; when it is greater than or equal to 8U, the automatic expansion limit is 10000GB.
  --policies.[N].step
    optional    integer    body    Expansion step (s%). The default value is 10. You can enter 10, 15, or 20. When automatic capacity expansion is triggered, the system automatically expands the current storage space by s%. (The value is not a multiple of 10 and rounded up to the nearest decimal point. The default minimum value is 10 GB. If the account balance is insufficient, the yearly/monthly DB instance scale-up fails.)
  --policies.[N].threshold
    optional    integer    body    Specifies the threshold for triggering automatic scale-out. The value can only be 80, 85, or 90. The default threshold is 90. When the used storage space reaches 90% of the total storage space, capacity expansion is triggered. The automatic capacity expansion threshold of a cluster instance refers to each shard.
  --switch_option
    optional    string    body    Indicates whether to enable automatic capacity expansion.
    - on: Enable the automatic disk capacity expansion policy.
    - off: Disable the automatic disk capacity expansion policy.
    The default value is on.
```

## Examples

1. Run `hcloud DDS SetAutoEnlargePolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS SetAutoEnlargePolicies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "policies": [
      {
        "instance_id": "value",
        "size": 1,
        "step": 1,
        "threshold": 1
      }
    ],
    "switch_option": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS SetAutoEnlargePolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
