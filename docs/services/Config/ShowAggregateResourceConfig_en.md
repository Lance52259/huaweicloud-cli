# ShowAggregateResourceConfig

This API is used to query details about a specific resource in a source account.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-resource-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Config ShowAggregateResourceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregateResourceConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aggregator_id": "value",
    "resource_identifier": {
      "provider": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value",
      "source_account_id": "value",
      "type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregateResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
