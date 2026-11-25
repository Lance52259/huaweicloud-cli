# ListInstance

Query the list of instances

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID
  --limit
    optional    integer    query    Number of items to return, default is 100, maximum is 100. **Note: The offset and limit parameters must be used together.**
  --offset
    optional    integer    query    Starting index, default is 0. **Note: The offset and limit parameters must be used together.**
  --status
    optional    string    query    Instance status.
    Options:
    - **Initial**: initializing
    - **Creating**: creating
    - **Running**: running
    - **Unavailable**: unavailable
    - **Frozen**: frozen
    - **DeploymentAbnormal**: deployment abnormal
    - **PartiallyUnavailable**: partially unavailable
    - **CoreDialFailed**: core dial test failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID
  instances.[N].name
    string    Instance name
  instances.[N].description
    string    Instance description
  instances.[N].vpc_id
    string    User's Virtual Private Cloud (VPC) ID
  instances.[N].subnet_id
    string    User subnet network ID
  instances.[N].spec
    string    Instance specification
  instances.[N].version
    string    Instance version
  instances.[N].charge_mode
    string    Instance billing mode
  instances.[N].access_address
    string    Access address
  instances.[N].created_at
    string    Instance creation time
  instances.[N].updated_at
    string    Instance update time
  instances.[N].expires_at
    string    Instance expiration time
  instances.[N].status
    string    Instance status.
    Options:
    - **Initial**: initializing
    - **Creating**: creating
    - **Running**: running
    - **Unavailable**: unavailable
    - **Frozen**: frozen
    - **DeploymentAbnormal**: deployment abnormal
    - **PartiallyUnavailable**: partially unavailable
    - **CoreDialFailed**: core dial test failed
  instances.[N].obs_bucket_name
    string    OBS bucket name
  instances.[N].project_id
    string    Project ID
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].user_def_obs
    boolean    Whether it is a user-specified OBS bucket
  instances.[N].product_id
    string    Product ID
  instances.[N].order_id
    string    Order ID (reserved field for periodic packages)
  instances.[N].vpc_name
    string    VPC name
  instances.[N].vpc_cidr
    string    VPC available subnet range
  instances.[N].subnet_name
    string    VPC subnet name
  instances.[N].subnet_cidr
    string    Subnet segment
  instances.[N].vpcep_service_id
    string    ID of the VPC endpoint service for the instance
  instances.[N].tags.[N].key
    string    Tag key, up to 128 Unicode characters.
  instances.[N].tags.[N].value
    string    Tag value, up to 255 Unicode characters.
  total
    integer    Total number of instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "access_address": "762165ca-132e-4915-b6be-9a2b9d03d19d.cer.cn-north-7.myhuaweicloud.com",
      "charge_mode": "postPaid",
      "created_at": "2020-11-21T08:49:30.316Z",
      "description": "",
      "expires_at": "0001-01-01T00:00:00Z",
      "id": "c6bc8d38-e14d-4767-a5c1-d55db63a2fb4",
      "name": "first-blood",
      "spec": "basic",
      "status": "Running",
      "subnet_id": "6b638754-2b95-47d7-9f90-632c8706ece7",
      "updated_at": "2020-11-21T08:49:30.316Z",
      "version": "v1",
      "vpc_id": "0d09f1bc-95fb-4e04-90c6-1ac60daa2c07"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
