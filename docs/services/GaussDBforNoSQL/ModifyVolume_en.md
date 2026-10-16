# ModifyVolume

This API is used to scale instance storage.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. To obtain the value, call the Querying Instances and Details API. If no instance is available, call the Creating an Instance API to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --size
    required    integer    body    **Definition**
    Requested storage space in GB. The value is an integer.
    **Constraints**
    - To scale up storage, ensure the new storage space is greater than the current one.
      - To scale up classic storage, you need to select at least 1 GB each time. The value must be an integer.
      - To scale up cloud native storage, you need to select at least 10 GB each time. The value must be an integer multiple of 10.
    - The target storage after scale-down must exceed 125% of the used storage. The value is rounded up.
      - To scale down classic storage, you need to select at least 1 GB each time. The value must be an integer.
      - To scale down cloud native storage, you need to select at least 100 GB each time. The value must be an integer multiple of 10.
    **Range**
    The maximum and minimum storage space depends on the API type and specifications.
    - For details about GeminiDB Cassandra instances, see Instance Specifications.
    - For details about GeminiDB Redis instances, see Instance Specifications.
    **Default Value**
    N/A
  --is_auto_pay
    optional    boolean    body    **Definition**
    Whether the order is automatically paid from your account when you scale up the storage of a yearly/monthly instance. This parameter does not affect the payment mode of automatic renewal.
    **Constraints**
    N/A
    **Range**
    - true: An order is automatically paid from user's account.
    - false: An order is manually paid by a user. The default value is false.
    **Default Value**
    false
```

## Examples

```bash
hcloud GaussDBforNoSQL ModifyVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**
    Task ID. This parameter is returned only for pay-per-use instances.
    **Range**
    N/A
  order_id
    string    **Definition**
    Order ID. This parameter is returned only when storage space of a yearly/monthly instance is scaled.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc",
  "order_id": "CS20070721568OVO9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
