# CollectRemediationExecutionStatusesSummary

This API is used to collect remediation results.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-execution-statuses/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --resource_keys.[N].resource_id
    required    string    body    Resource ID.
  --resource_keys.[N].resource_provider
    required    string    body    Cloud service name, to be compatible with some policyState where the cloud service name is empty in the compliance result, the value can be an empty string.
  --resource_keys.[N].resource_type
    required    string    body    Resource type, to be compatible with some policyState where the resource type is empty in the compliance result, the value can be an empty string.
```

## Examples

1. Run `hcloud Config CollectRemediationExecutionStatusesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resource_keys": [
      {
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": null
  },
  "value": [
    {
      "invocation_time": "2024-01-17T09:39:19Z",
      "message": "Execution success.",
      "resource_key": {
        "resource_id": "resource_id1",
        "resource_provider": "resource_provider1",
        "resource_type": "resource_type1"
      },
      "state": "SUCCEEDED"
    },
    {
      "invocation_time": "2024-01-17T09:41:20Z",
      "message": "You do not have the permission to invoke functionGraph.",
      "resource_key": {
        "resource_id": "resource_id1",
        "resource_provider": "resource_provider2",
        "resource_type": "resource_type2"
      },
      "state": "FAILED"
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
### Error response example (HTTP 404)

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
