# ChangeCloudPhoneServerModel

This API is used to modify the flavor of a cloud phone server. After the API is successfully called, the flavor change will be completed in about 2 minutes. On the **My Orders** page of the management console, you can view that the order status is **Successful**. Also, if you query the server details on the **My Orders** page, you can see that the new flavor has been applied.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/servers/change-server-model`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --phone_model_name
    required    string    body    Specifies the target flavor of the cloud phone. The cloud phone quantity must be the same as that before the change. The cloud phone flavor must match the flavor of the target cloud phone server.
  --server_id
    required    string    body    Specifies the unique identifier of the cloud phone server. You can modify the specifications of only specified servers.
  --server_model_name
    required    string    body    Specifies the specifications of the target cloud phone server. The value contains a maximum of 64 bytes. Specifications can be switched only between servers of the same generation.
  --extend_param.is_auto_pay
    optional    integer    body    Indicates whether to enable automatic payment. By default, automatic payment is disabled. If the specifications are upgraded, you need to pay extra fees. If the specifications are degraded, you will be automatically refunded.
    - 1: automatic payment
    - 0: no
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ChangeCloudPhoneServerModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ChangeCloudPhoneServerModel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extend_param": {
      "is_auto_pay": 1
    },
    "phone_model_name": "rx1.cp.sp.c105.d8.e5v5",
    "server_id": "a176d8625981453bbafbc0a321d8d6a1",
    "server_model_name": "physical.rx1.xlarge.special"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ChangeCloudPhoneServerModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  order_id
    string    Specifies the order ID. The value can contain a maximum of 64 bytes.
  product_id
    string    Specifies the product ID, which can contain a maximum of 64 bytes.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Specifies the task error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS1710111105S8IPB",
  "product_id": "00301-25217-0--0",
  "request_id": "1564567b8bab40f34711234cb80d8574"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
