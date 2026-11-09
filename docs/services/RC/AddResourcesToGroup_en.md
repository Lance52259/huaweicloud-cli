# AddResourcesToGroup

Add one or more resources to a resource group. The current user must have the resourcecenter:group:addResource permission.

- Service: RC (RC)
- API Version: v1
- Request: `PUT /v1/resource-center/groups/{{group_id}}/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Resource group ID
  --resource_ids.[N]
    required    array<string>    body    Resource ID list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RC AddResourcesToGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC AddResourcesToGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RC AddResourcesToGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N]
    array<string>    List of successfully added resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
      "created": "2020-02-29T09:39:19Z",
      "ep_id": "0",
      "ep_name": "default",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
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
    },
    {
      "checksum": "2fa729ce34155377fe895ebd70e2523632ca34a7310d8a94e00a74b0d4f8ce76",
      "created": "2020-06-10T03:38:42Z",
      "ep_id": "0",
      "ep_name": "default",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "id": "274698f1-6ae5-4572-b026-edd5e3186343",
      "name": "listener-cfcc",
      "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
      "project_name": "cn-north-5",
      "properties": {
        "admin_state_up": true,
        "connection_limit": -1,
        "created_at": "2020-06-10T03:38:42",
        "default_pool_id": "524996fb-423e-46df-8ba4-cc00fb810cb8",
        "description": "",
        "http2_enable": false,
        "id": "274698f1-6ae5-4572-b026-edd5e3186343",
        "insert_headers": {
          "X-Forwarded-ELB-IP": false,
          "X-Forwarded-Host": true
        },
        "loadbalancers": [
          {
            "id": "eafba5b9-c67f-4f32-a820-4bc48c0474ee"
          }
        ],
        "name": "listener-cfcc",
        "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "protocol": "TCP",
        "protocol_port": 80,
        "sni_container_refs": [],
        "tags": [],
        "tenant_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "updated_at": "2020-06-10T03:38:43"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "purchase_model": "free",
      "region_id": "cn-north-5",
      "tags": {},
      "type": "listeners",
      "updated": "2020-06-10T03:38:43Z"
    }
  ]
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
