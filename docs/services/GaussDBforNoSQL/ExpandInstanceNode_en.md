# ExpandInstanceNode

This API is used to add nodes for a specified cluster instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/enlarge-node`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --num
    required    integer    body    Number of new nodes
  --is_auto_pay
    optional    string    body    Payment method. When creating a yearly/monthly DB instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal.
    - true: indicates that the fee is automatically paid from the account.
    - false: indicates that the fee is manually paid from the account. This payment method is used by default.
  --subnet_id
    optional    string    body    ID of the subnet where the new node is deployed.
    - This parameter is passed only when a new node is added to a GeminiDB Cassandra instance.
    - The passed subnet ID must belong to the VPC where the current instance is deployed.
    - If this parameter is not passed, the system will allocate a subnet with sufficient IP addresses for the new node.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ExpandInstanceNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ExpandInstanceNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": "string",
    "num": 0,
    "subnet_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ExpandInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use instances.
  order_id
    string    Order ID. This parameter is returned when a yearly/monthly instance is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
