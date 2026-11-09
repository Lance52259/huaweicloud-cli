# ShowAggregateResourceConfig

This API is used to query details about a specific resource in a source account.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-resource-config`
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
  --resource_identifier.provider
    required    string    body    Specifies the cloud service type.
  --resource_identifier.region_id
    required    string    body    Specifies the region to which the resource belongs.
  --resource_identifier.resource_id
    required    string    body    Specifies the resource ID.
  --resource_identifier.source_account_id
    required    string    body    Specifies the source account ID.
  --resource_identifier.type
    required    string    body    Specifies the resource type.
  --resource_identifier.resource_name
    optional    string    body    Specifies the resource name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowAggregateResourceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregateResourceConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggregator_id": "string",
    "resource_identifier": {
      "provider": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "source_account_id": "string",
      "type": "string"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowAggregateResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_id
    string    Specifies the resource ID.
  aggregator_id
    string    Specifies the resource aggregator ID.
  aggregator_domain_id
    string    Specifies the resource aggregator account.
  domain_id
    string    Specifies the ID of the account to which the aggregated resource belongs.
  ep_id
    string    Specifies the enterprise project ID.
  provider
    string    Specifies the cloud service name.
  type
    string    Specifies the resource type.
  name
    string    Specifies the resource name.
  region_id
    string    Specifies the region ID.
  project_id
    string    Specifies the project ID in IaaS OpenStack.
  created
    string    Specifies the time when the resource was created.
  updated
    string    Specifies the time when the resource was updated.
  tags.{*}
    string    Specifies the resource tag.
  properties.{*}
    object    Specifies properties of the resource.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregator_domain_id": "e74e043fab784a45ad88f5ef6a4bcffc",
  "aggregator_id": "7ca3447830bd49c9b630a99680eaf90f",
  "created": "2022-10-24T07:03:40.000+00:00",
  "domain_id": "3fd23817bd85480e8dc4f520075de348\"",
  "ep_id": 0,
  "name": "vpc-xxx",
  "project_id": "377cd852c57e4e949fc27c4882310364",
  "properties": {
    "cidr": "192.168.0.0/16",
    "status": "OK"
  },
  "provider": "vpc",
  "region_id": "regionid1",
  "resource_id": "1a429d95-3723-4bfa-b54a-19f041f66fe5",
  "type": "vpcs",
  "updated": "2022-10-24T07:04:17.000+00:00"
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
