# ListOrchestrations

This API is used to view orchestration rules.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --orchestration_id
    optional    string    query    Orchestration rule ID. 
    
    Separate multiple orchestration rule IDs with commas (,). The maximum number of IDs is the maximum number of rules that can be bound to an API. For details, see "Quotas" in APIG Service Overview.
  --orchestration_name
    optional    string    query    Orchestration rule name.
  --precise_search
    optional    string    query    Parameter name for exact matching. Separate multiple parameter names with commas (,). Only orchestration_name is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListOrchestrations/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListOrchestrations/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "orchestration_id": "value",
    "orchestration_name": "value",
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListOrchestrations/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  orchestrations.[N]
    array<string>    Orchestration rule basic information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orchestrations": [
    {
      "orchestration_create_time": "2023-07-02T12:31:23.353Z",
      "orchestration_id": "76545e81d9cb4424bf704ef2b0ac7600",
      "orchestration_mapped_param": {
        "mapped_param_location": "header",
        "mapped_param_name": "shared-tag",
        "mapped_param_type": "number"
      },
      "orchestration_name": "orchestration_demo_1",
      "orchestration_strategy": "list",
      "orchestration_update_time": "2023-07-02T13:31:23.353Z"
    },
    {
      "orchestration_create_time": "2023-07-02T12:31:23.353Z",
      "orchestration_id": "yt655e81d9cb4424bf704ef2b0ac7600",
      "orchestration_mapped_param": {
        "mapped_param_location": "header",
        "mapped_param_name": "shared-tag",
        "mapped_param_type": "number"
      },
      "orchestration_name": "orchestration_demo_2",
      "orchestration_strategy": "range",
      "orchestration_update_time": "2023-07-02T13:31:23.353Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
