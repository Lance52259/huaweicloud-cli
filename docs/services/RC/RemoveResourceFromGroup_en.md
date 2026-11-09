# RemoveResourceFromGroup

Remove a resource from a resource group. The current user must have the resourcecenter:group:removeResource permission.

- Service: RC (RC)
- API Version: v1
- Request: `DELETE /v1/resource-center/groups/{{group_id}}/resources/{{resource_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Resource group ID
  --resource_id
    required    string    path    Resource ID
```

## Examples

```bash
hcloud RC RemoveResourceFromGroup --cli-profile=profileName --group_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Resource ID
  name
    string    Resource name
  provider
    string    Cloud service name
  type
    string    Resource type
  region_id
    string    Region ID
  project_id
    string    Project ID in OpenStack
  project_name
    string    Project name in OpenStack
  ep_id
    string    Enterprise project ID
  ep_name
    string    Enterprise project name
  checksum
    string    Resource detail checksum
  created
    string    Resource creation time
  updated
    string    Resource update time
  provisioning_state
    string    Resource provisioning state
  tags.{*}
    string    Resource tags
  properties.{*}
    object    Resource detail properties
  state
    string    Resource state, Normal (retained) / Deleted
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
  "created": "2020-02-29T09:39:19Z",
  "ep_id": "0",
  "ep_name": "default",
  "group_id": "",
  "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
  "name": "elb-265a",
  "project_id": "05498e12458025102ff5c0061a584a9f",
  "project_name": "cn-north-4_region_service",
  "properties": {
    "admin_state_up": true,
    "created_at": "2020-02-29T09:39:19",
    "description": "",
    "enterprise_project_id": "0",
    "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
    "listeners": [
      {
        "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
      }
    ],
    "name": "elb-265a",
    "operating_status": "ONLINE",
    "pools": [
      {
        "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
      }
    ],
    "project_id": "05498e12458025102ff5c0061a584a9f",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "tags": [],
    "tenant_id": "05498e12458025102ff5c0061a584a9f",
    "updated_at": "2020-02-29T09:39:19",
    "vip_address": "192.168.1.127",
    "vip_port_id": "5968aa0e-df6a-42c8-adc3-af6acd482163",
    "vip_subnet_id": "4f91dfd8-cc4f-4c84-bbfd-8518e6b60cad"
  },
  "provider": "elb",
  "provisioning_state": "Succeeded",
  "purchase_model": "free",
  "region_id": "cn-north-4",
  "tags": {},
  "type": "loadbalancers",
  "updated": "2020-02-29T09:39:19Z"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
