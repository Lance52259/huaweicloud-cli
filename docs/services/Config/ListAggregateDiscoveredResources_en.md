# ListAggregateDiscoveredResources

This API is used to query resources of a resource aggregator account.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --filter.account_id
    optional    string    body    Specifies the account ID.
  --filter.region_id
    optional    string    body    Specifies the region ID.
  --filter.resource_id
    optional    string    body    Specifies the resource ID.
  --filter.resource_name
    optional    string    body    Specifies the resource name.
  --provider
    optional    string    body    Specifies the cloud service type.
  --resource_type
    optional    string    body    Specifies the resource type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListAggregateDiscoveredResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListAggregateDiscoveredResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggregator_id": "string",
    "filter": {
      "account_id": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string"
    },
    "provider": "string",
    "resource_type": "string"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListAggregateDiscoveredResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_identifiers.[N].resource_id
    string    Specifies the resource ID.
  resource_identifiers.[N].resource_name
    string    Specifies the resource name.
  resource_identifiers.[N].provider
    string    Specifies the cloud service type.
  resource_identifiers.[N].type
    string    Specifies the resource type.
  resource_identifiers.[N].source_account_id
    string    Specifies the source account ID.
  resource_identifiers.[N].region_id
    string    Specifies the region to which the resource belongs.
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
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  },
  "resource_identifiers": [
    {
      "provider": "vpc",
      "region_id": "region1",
      "resource_id": "1a429d95-3723-4bfa-b54a-19f041f66fe5",
      "resource_name": "vpc1",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
    },
    {
      "provider": "vpc",
      "region_id": "region2",
      "resource_id": "3d23d144-82e8-4c7c-b0f7-06e4f413d0ee",
      "resource_name": "vpc2",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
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
