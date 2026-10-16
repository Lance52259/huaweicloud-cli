# AddReadonlyNode

Add a read-only node to a DDS replica set instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/readonly-node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition:**
    Instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
    **Constraints:**
    N/A.
    **Range:**
    N/A.
    **Default Value:**
    N/A.
  --num
    required    integer    body    **Definition:**
    Number of read-only nodes to be added.
    **Constraints:**
    N/A.
    **Range:**
    1–5.
    **Default Value:**
    N/A.
  --spec_code
    required    string    body    **Definition:**
    Resource specification code. For details, see the value of spec_code in the API for querying database specifications. Example: dds.mongodb.c6.large.4.rr.
    **Constraints:**
    N/A.
    **Range:**
    N/A.
    **Default Value:**
    N/A.
  --availability_zone
    optional    string    body    **Definition:**
    AZ ID of the new read-only node. You can obtain this parameter from the response of the API for querying instance details.
    **Constraints:**
    This parameter takes effect only for instances deployed in multiple AZs. Only one AZ can be specified, and it must be one of the AZs of the current instance.
    **Range:**
    N/A.
    **Default Value:**
    If this parameter is not specified, new read-only nodes will be evenly distributed across the AZs where the primary and standby nodes reside.
  --delay
    optional    integer    body    **Definition:**
    Synchronization delay time.
    **Constraints:**
    This parameter is not supported for cluster instances.
    **Range:**
    0–1200 seconds.
    **Default Value:**
    N/A.
  --group_id
    optional    string    body    **Definition:**
    Target Shard group ID. This parameter is required when adding read-only nodes to a cluster instance.
    **Constraints:**
    This parameter is not supported for replica set instances.
    **Range:**
    N/A.
    **Default Value:**
    N/A.
  --is_auto_pay
    optional    boolean    body    **Definition:**
    This parameter can be specified when adding a read-only node for a yearly/monthly instance, indicating whether to automatically pay from your account. This parameter does not affect the payment method for automatic renewal.
    **Constraints:**
    N/A.
    **Range:**
    - true: indicates automatic payment from the account.
    - false: indicates manual payment from the account. This mode is used by default.
    **Default Value:**
    false.
```

## Examples

1. Run `hcloud DDS AddReadonlyNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS AddReadonlyNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "availability_zone": "value",
    "delay": 1,
    "group_id": "value",
    "is_auto_pay": true,
    "num": 1,
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS AddReadonlyNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition:**
    Task ID. This parameter is returned only for pay-per-use instances.
    **Range:**
    N/A.
  order_id
    string    **Definition:**
    Order ID. This parameter is returned only when the number of nodes in yearly/monthly DB instances is expanded.
    **Range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "4008c8914b624785a02ab7966d4d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
