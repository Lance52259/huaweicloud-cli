# ResizeFlavor

This API is used to change the node class of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --spec_code
    required    string    body    Resource specification code of the new node class.
  --group_id
    optional    string    body    This parameter is not required if the instance has only one node group. Each instance has one node group by default. If you need to create multiple node groups, set this parameter to the ID of the group whose node class you want to change.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid when you change the node class of a yearly/monthly instance. This parameter does not affect the billing mode of automatic renewal. The value can be: true, indicating that the order will be automatically paid from your account. false (default value), indicating that the order needs to be manually paid from your account.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ResizeFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ResizeFlavor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "3e5a9063d3b84729b0a3310fad3a0942gr09",
    "is_auto_pay": false,
    "spec_code": "ddm.c6s.4xlarge.2"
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
hcloud DDM ResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the task of changing node class. This parameter is returned only when you change the node class of a pay-per-use instance.
  order_id
    string    Order ID. This parameter is returned only when you change the node class of a yearly/monthly instance.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "2x414788a5112333a02390e2eb0ea227"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
