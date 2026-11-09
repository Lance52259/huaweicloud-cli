# ExpandInstanceNodes

This API is used to add nodes to a specified DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/action/enlarge`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --flavor_id
    required    string    body    Flavor ID of the VM for deploying the DDM instance that is to be scaled out.
  --node_number
    required    integer    body    Number of nodes to be added.
  --available_zones.[N]
    optional    array<string>    body    Available zone codes, this parameter is returned only when a yearly/monthly instance is changed, the number of az code should equal to node_number.
  --group_id
    optional    string    body    Group ID, which specifies the node group that is scaled out. This parameter must be specified if there are more than one node group.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid when you change the node class of a yearly/monthly instance. This parameter does not affect the billing mode of automatic renewal. The value can be: true, indicating that the order will be automatically paid from your account. false (default value), indicating that the order needs to be manually paid from your account.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ExpandInstanceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ExpandInstanceNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "flavor_id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
    "group_id": "f080abf2010d45118068c28c8958f5fcgr09",
    "is_auto_pay": true,
    "node_number": 2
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
hcloud DDM ExpandInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instanceId
    string    DDM instance ID.
  instanceName
    string    DDM instance name, this parameter is returned only when a pay-per-use instance are changed.
  jobId
    string    Task ID, this parameter is returned only when a pay-per-use instance is changed.
  orderId
    string    Order ID, this parameter is returned only when a yearly/monthly instance is changed."
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceId": "28e8841d0b9c4f6a9a30742ee60e1068in09",
  "instanceName": "BUG-ddm-fb88-test",
  "jobId": "1eb697c0-1842-43a3-8671-f562d0385cb9"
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
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
