# ShowInstance

Get instance details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
```

## Examples

```bash
hcloud SWR ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Instance ID
  name
    string    Instance name
  description
    string    Instance description
  vpc_id
    string    User's Virtual Private Cloud (VPC) ID
  subnet_id
    string    User subnet network ID
  spec
    string    Instance specification
  version
    string    Instance version
  charge_mode
    string    Instance billing mode
  access_address
    string    Access address
  created_at
    string    Instance creation time
  updated_at
    string    Instance update time
  expires_at
    string    Instance expiration time
  status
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
  obs_bucket_name
    string    OBS bucket name
  project_id
    string    Project ID
  enterprise_project_id
    string    Enterprise project ID
  user_def_obs
    boolean    Whether it is a user-specified OBS bucket
  product_id
    string    Product ID
  order_id
    string    Order ID (reserved field for periodic packages)
  vpc_name
    string    VPC name
  vpc_cidr
    string    VPC available subnet range
  subnet_name
    string    VPC subnet name
  subnet_cidr
    string    Subnet segment
  vpcep_service_id
    string    ID of the VPC endpoint service for the instance
  tags.[N].key
    string    Tag key, up to 128 Unicode characters.
  tags.[N].value
    string    Tag value, up to 255 Unicode characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
