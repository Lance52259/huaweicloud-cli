# ListTrackedResources

Querying all resources recorded by the resource recorder. To call this API, you must have the rms:resources:list permission.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/tracked-resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --ep_id
    optional    string    query    Specifies the enterprise project ID.
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the maximum number of resources to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --name
    optional    string    query    Specifies the resource name.
  --region_id
    optional    string    query    Specifies the region ID.
  --resource_deleted
    optional    boolean    query    Indicating whether deleted resources need to be returned. This parameter is set to false by default.
  --tags
    optional    array    query    Specifies tags.
  --type
    optional    string    query    Specifies the resource type (provider.type).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListTrackedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListTrackedResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "region_id": "value",
    "resource_deleted": true,
    "tags": [
      "value1"
    ],
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListTrackedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N]
    array<string>    Specifies the resource list.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESJhIkNGEzNWYxMmYtZjM0NC00YTNkLWE1NDEtZWFjMDBiNDIzMjg1GgTGWJss"
  },
  "resources": [
    {
      "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
      "created": "2020-02-29T09:39:19Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
      "name": "elb-265a",
      "project_id": "05498e12458025102ff5c0061a584a9f",
      "project_name": "regionid1_region_service",
      "properties": {
        "created_at": "2020-02-29T09:39:19",
        "description": "",
        "listeners": [
          {
            "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
          }
        ],
        "pools": [
          {
            "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
          }
        ],
        "provisioning_status": "ACTIVE",
        "tenant_id": "05498e12458025102ff5c0061a584a9f"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "loadbalancers",
      "updated": "2020-02-29T09:39:19Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
