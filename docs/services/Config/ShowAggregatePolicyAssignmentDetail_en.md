# ShowAggregatePolicyAssignmentDetail

This API is used to query details about a specified aggregated assignment.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignment/detail`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --account_id
    required    string    body    Specifies the source account ID.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --policy_assignment_id
    required    string    body    Specifies the assignment ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_id": "value",
    "aggregator_id": "value",
    "policy_assignment_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregator_name": "aggregator",
  "created": "2023-04-03T06:40:12.846Z",
  "created_by": "customer",
  "description": "A resource is non-compliant if it does not have a specified tag.",
  "id": "64104fff86952b3af614cabb",
  "name": "required-tag-check",
  "period": null,
  "policy_assignment_type": "builtin",
  "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": null,
    "resource_type": null,
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "tags": [
    {
      "key": "tagkey",
      "value": "tagValue"
    }
  ],
  "updated": "2023-04-03T06:40:12.846Z"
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
