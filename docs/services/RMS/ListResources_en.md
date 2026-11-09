# ListResources

This API is used to query all your resources of a specific type and you must have the rms:resources:list permission. For example, to query ECSs whose resource type is ecs.cloudservers in RMS, you must set provider to ecs and type to cloudservers in the request. For details about supported services and resource types, see "Supported Services and Regions" (https://console.huaweicloud.com/rms/#/resources/supported).

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/provider/{{provider}}/type/{{type}}/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --provider
    required    string    path    Specifies the provider name.
  --type
    required    string    path    Specifies the resource type name.
  --ep_id
    optional    string    query    Specifies the enterprise project ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --region_id
    optional    string    query    Specifies the region ID.
  --tag
    optional    object    query    Specifies the tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS ListResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS ListResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "provider": "value",
    "type": "value"
  },
  "query": {
    "ep_id": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].id
    string    Specifies the resource ID.
  resources.[N].name
    string    Specifies the resource name.
  resources.[N].provider
    string    Specifies the provider name.
  resources.[N].type
    string    Specifies the resource type.
  resources.[N].region_id
    string    Specifies the region ID.
  resources.[N].project_id
    string    Specifies the project ID in OpenStack.
  resources.[N].project_name
    string    Specifies the project name in OpenStack.
  resources.[N].ep_id
    string    Specifies the enterprise project ID.
  resources.[N].ep_name
    string    Specifies the enterprise project name.
  resources.[N].checksum
    string    Specifies the resource checksum.
  resources.[N].created
    string    Specifies the time when the resource is created.
  resources.[N].updated
    string    Specifies the time when the resource is updated.
  resources.[N].provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  resources.[N].tags.{*}
    string    Specifies the resource tag.
  resources.[N].properties.{*}
    object    Specifies the resource properties.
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
    "current_count": 2,
    "next_marker": null
  },
  "resources": [
    {
      "checksum": "89ca775e88e04b2c200ccbf9e219ad0d7da42e3f446e5c953d443288134eec41",
      "created": "2020-02-21T08:41:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "7ffd8564-d88a-4bc9-ab51-d8b79a57d0e6",
      "name": "vpc-489c",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test"
      },
      "type": "vpcs",
      "updated": "2020-02-21T08:41:05Z"
    },
    {
      "checksum": "db2aad42804951c03a724b7501da9b6b4c14d319dd319d76bb7c658f256a37b0",
      "created": "2020-02-24T08:43:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "b63b33b7-f48c-4048-995b-0445d124a445",
      "name": "VPC_TEST3_20200224163856",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test1"
      },
      "type": "vpcs",
      "updated": "2020-08-11T11:55:08Z"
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
