# CollectRemediationExecutionStatusesSummary

This API is used to collect remediation results.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-execution-statuses/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CollectRemediationExecutionStatusesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resource_keys": [
      {
        "resource_id": "string",
        "resource_provider": "string",
        "resource_type": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].resource_key.resource_id
    string    Resource ID.
  value.[N].resource_key.resource_provider
    string    Cloud service name, to be compatible with some policyState where the cloud service name is empty in the compliance result, the value can be an empty string.
  value.[N].resource_key.resource_type
    string    Resource type, to be compatible with some policyState where the resource type is empty in the compliance result, the value can be an empty string.
  value.[N].invocation_time
    string    The start time of remediation.
  value.[N].state
    string    Execution result of remediation.
  value.[N].message
    string    Information of remediation execution.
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
