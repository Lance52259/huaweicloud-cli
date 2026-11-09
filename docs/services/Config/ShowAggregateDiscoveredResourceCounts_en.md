# ShowAggregateDiscoveredResourceCounts

This API is used to query the number of resources of a resource aggregator account. The number can be counted by **filter** and **GroupByKey**.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resource-counts`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --group_by_key
    required    string    body    Specifies the key used to group resource counts. Its value can be **RESOURCE_TYPE** or **ACCOUNT_ID**.
  --filter.account_id
    optional    string    body    Specifies the account ID.
  --filter.region_id
    optional    string    body    Specifies the region ID.
  --filter.resource_type
    optional    string    body    Specifies the resource type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton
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
      "resource_type": "string"
    },
    "group_by_key": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_by_key
    string    Specifies the key for grouping resource counts.
  grouped_resource_counts.[N].group_name
    string    Specifies the group name.
  grouped_resource_counts.[N].resource_count
    integer    Specifies the number of resources.
  total_discovered_resources
    integer    Specifies the total number of resources in a filtered resource aggregator account.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_by_key": "DOMAIN",
  "grouped_resource_counts": [
    {
      "group_name": "3fd23817bd85480e8dc4f520075de348",
      "resource_count": 23
    }
  ],
  "total_discovered_resources": 23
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
