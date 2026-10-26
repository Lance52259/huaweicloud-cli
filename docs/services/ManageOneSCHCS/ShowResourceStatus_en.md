# ShowResourceStatus

Querying Resource Details.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/resource-lifecycle/v3.0/resources/status
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/resource-lifecycle/v3.0/resources/status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_ids.[N]
    required    array<string>    body    Indicates the resource ID list.
  --cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 128 characters.
  --region_id
    optional    string    body    Indicates the region ID.
  --relation_resources
    optional    string    body    Indicates get the associated resources.
  --source
    optional    string    body    Indicates the source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowResourceStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowResourceStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "region_id": "value",
    "relation_resources": "value",
    "resource_ids": [
      {}
    ],
    "source": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowResourceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": [
    {
      "az_id": "333444",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d1",
      "is_in_recyclebin": false,
      "product_id": "default_ecs_product",
      "region_id": "4434",
      "resource_name": "ECSTEST01",
      "resource_type": "string",
      "status": "normal",
      "tenancy": "2017-12-27 10:11:52"
    },
    {
      "az_id": "22222",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d2",
      "is_in_recyclebin": true,
      "product_id": "226fbe356b144051a4e7c93aad5ad8d2",
      "region_id": "121212",
      "resource_name": "ECSTEST02",
      "resource_type": "string",
      "status": "expired",
      "tenancy": "2017-12-27 10:11:52"
    },
    {
      "az_id": "444444",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d4",
      "is_in_recyclebin": false,
      "product_id": "226fbe356b144051a4e7c93aad5ad8d4",
      "region_id": "33333",
      "resource_name": "ECSTEST03",
      "resource_type": "string",
      "status": "deleted",
      "tenancy": "2017-12-27 10:11:52"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
