# ShowAutoEnlargePolicy

Querying the Automatic Disk Capacity Expansion Policy.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-enlarge-volume-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID.
```

## Examples

```bash
hcloud DDS ShowAutoEnlargePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_option
    string    Indicates whether to enable automatic capacity expansion.
    - on：Enable the automatic disk capacity expansion policy.
    - off: Disable the automatic disk capacity expansion policy.
    The default value is on.
  policy.instance_id
    string    Specifies the instance ID.
  policy.threshold
    integer    Specifies the threshold for triggering automatic scale-out. The value can only be 80, 85, or 90. The default threshold is 90. When the used storage space reaches 90% of the total storage space, capacity expansion is triggered. The automatic capacity expansion threshold of a cluster instance refers to each shard.
  policy.step
    integer    Expansion step (s%). The default value is 10. You can enter 10, 15, or 20. When automatic capacity expansion is triggered, the system automatically expands the current storage space by s%. (The value is not a multiple of 10 and rounded up to the nearest decimal point. The default minimum value is 10 GB. If the account balance is insufficient, the yearly/monthly DB instance scale-up fails.)
  policy.size
    integer    The maximum expansion limit, which means that automatic expansion will no longer be triggered once it reaches the upper limit. When the instance specification is less than 8U, the automatic expansion limit is 5000GB; when it is greater than or equal to 8U, the automatic expansion limit is 10000GB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "instance_id": "93e4b3eda14349b1b870f72829bc3b9bin02",
    "size": 5000,
    "step": 10,
    "threshold": 90
  },
  "switch_option": "off"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
