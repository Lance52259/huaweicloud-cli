# ExpandDdmInstanceNodes

This API is used to add nodes to a specified DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --nodes.[N].available_zone
    required    string    body    AZ of the node
  --group_id
    optional    string    body    Group ID, which specifies the node group that is scaled out. This parameter must be specified if there are more than one node group.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid when you change the node class of a yearly/monthly instance. This parameter does not affect the billing mode of automatic renewal. The value can be: true, indicating that the order will be automatically paid from your account. false (default value), indicating that the order needs to be manually paid from your account.
  --subnet_id
    optional    string    body    Subnet ID. This parameter must be specified if there are more than one subnet id in node group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ExpandDdmInstanceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ExpandDdmInstanceNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "f080abf2010d45118068c28c8958f5fcgr09",
    "is_auto_pay": true,
    "nodes": [
      {
        "available_zone": "az1"
      }
    ],
    "subnet_id": "f942f970-1a02-4eee-8927-xxxxxxxx"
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
hcloud DDM ExpandDdmInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. This parameter is returned only when pay-per-use instances are created.
  order_id
    string    Order ID. This parameter is returned only when yearly/monthly DB instances are created.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
