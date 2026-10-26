# ListNativeResources

Querying the native Resource List(HCS Cloud Federation Data Sync Scenario).

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/resource/v3.0/native/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type_name
    required    string    query    Indicates the resource type.
  --service_id
    required    string    query    Indicates the service type.
  --domain_id
    optional    string    query    Indicates the tenant ID.
  --ext_primary_key
    optional    string    query    Indicates the ext primary key.
  --limit
    optional    integer    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 500. The default value is 10.
  --project_id
    optional    string    query    Indicates the project ID.
  --region_id
    optional    string    query    Indicates the region ID.
  --resource_id
    optional    string    query    Indicates the resource ID.
  --start
    optional    integer    query    Indicates the start position for pagination query. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListNativeResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListNativeResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "ext_primary_key": "value",
    "limit": 1,
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "resource_type_name": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListNativeResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "az_id": "fsp137.type1",
      "cloud_resource_type": "ecs",
      "create_order_no": "20250529111301246913685",
      "create_time": "2025-05-29 11:18:01",
      "create_user_display_name": "xxxx",
      "create_user_id": "f426815f53c14073a2277bfc7500b9d3",
      "create_user_name": "v1_wgy01",
      "domain_id": "72fc33a02ef4459b98e18de06620093e",
      "enterprise_project_id": "1c1f3f21-fccf-4836-ac84-aafcc786825b",
      "enterprise_project_name": "wgy",
      "ep_id": "02a10348-be76-4600-96d1-406eeeb4bab4",
      "expire_date": "2026-05-29 15:59:59",
      "ext_primary_key": "A2974492-8E98-44DE-BC9D-D12A7685001E_CN-GLOBAL-137_",
      "id": "a2974492-8e98-44de-bc9d-d12a7685001e",
      "isDelEpsProResourceRel": false,
      "is_in_recyclebin": false,
      "product_id": "660315f3c4514fb4a1ebaa525da16695",
      "project_id": "547de4713ec040ff9fd30345f188b708",
      "properties": {
        "availability_zone": "fsp137.type1",
        "flavor": "1|1024|1u1g-min",
        "id": "A2974492-8E98-44DE-BC9D-D12A7685001E_CN-GLOBAL-137_",
        "image": "Image-CentOS_8.0_X86_64|41bb5e2c-0398-48c4-a038-5b5444b37e02",
        "os_type": "Linux",
        "private_ip_address": "xxx",
        "public_ip_address": "",
        "soft_deleted": "false",
        "status": "ACTIVE",
        "user_id": "f426815f53c14073a2277bfc7500b9d3",
        "vpc_id": "e1253f20-96c8-4aa8-9673-1f62c7419cf2"
      },
      "quota_unit": "02a10348-be76-4600-96d1-406eeeb4bab4",
      "region_id": "cn-global-137",
      "resource_name": "ecs-www-0002",
      "resource_owner": "wwww",
      "resource_status": "normal",
      "resource_type_name": "CLOUD_ECS_INSTANCE",
      "service_id": "ecs",
      "tags": {
        "CCE-Cluster-ID": "58b6054d-473e-11f0-8b63-0255ac100092",
        "CCE-Dynamic-Provisioning-Node": "4880196a-4c13-11f0-8b63-0255ac100092",
        "ssss": "c100092",
        "xxxx": "11112"
      },
      "updated_at": "2025-07-03 03:21:21",
      "vdc_id": "f10ab60d-6469-4a32-adf6-64b0d2b101d2"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
