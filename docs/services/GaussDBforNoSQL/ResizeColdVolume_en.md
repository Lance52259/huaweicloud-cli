# ResizeColdVolume

This API is used to scale up cold storage of an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/cold-volume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    Size (GB) of cold storage after scale-up
    **Constraints**
    - Select at least 1 GB each time, and the value must be an integer.
    - The maximum cold storage is 100,000 GB.
    **Range**
    N/A
    **Default Value**
    N/A
  --is_auto_pay
    optional    string    body    **Definition**
    Whether the order can be paid automatically from your account when you scale up cold storage of your instance. This parameter does not affect the payment mode of automatic renewal.
    **Constraints**
    N/A
    **Range**
    - true: An order is automatically paid from user's account.
    - false: An order is manually paid by a user. The default value is false.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ResizeColdVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**
    Task ID.
    **Range**
    N/A
  order_id
    string    **Definition**
    Order ID. This parameter is returned only when storage space of a yearly/monthly instance is scaled up.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
