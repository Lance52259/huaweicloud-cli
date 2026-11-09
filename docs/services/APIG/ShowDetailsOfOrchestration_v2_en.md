# ShowDetailsOfOrchestration

This API is used to query orchestration rule details.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations/{{orchestration_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --orchestration_id
    required    string    path    Orchestration rule ID.
```

## Examples

```bash
hcloud APIG ShowDetailsOfOrchestration/v2 --cli-profile=profileName --project_id=value --instance_id=value --orchestration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_preprocessing
    boolean    Indicates whether the policy is a preprocessing policy. A preprocessing policy generates only temporary parameters as the input of the subsequent parameter orchestration rule. And it cannot be used as the last orchestration rule except the default orchestration rule.
  orchestration_mapped_param.mapped_param_location
    string    Position of the orchestrated parameter. The value can be query or header.
  orchestration_mapped_param.mapped_param_name
    string    Name of the request parameter after orchestration. The value can contain 1 to 128 characters, including letters, digits, and hyphens (-). It must start with a letter and cannot be the same as an existing parameter name. By default, the parameter name is transparently transmitted to the backend.
  orchestration_mapped_param.mapped_param_type
    string    Type of the parameter after orchestration. The value can be string or number.
  orchestration_name
    string    Orchestration mapping rule name. 
    
    The name must be 3 to 64 characters long, start with a letter and use only letters, digits, and underscores (_). It must be unique in the same gateway.
  orchestration_strategy
    string    Orchestration policy. Options:
    - list
    - hash
    - range
    - hash_range
    - none_value
    - default
    - head_n
    - tail_n. 
    If the orchestration policy is list, the number of objects in orchestration_map multiplied by that in map_param_list cannot exceed 3,000.
  orchestration_map.[N].intercept_length
    integer    Truncation length. The value ranges from 1 to 100. This parameter is mandatory when the policy type is head_n or tail_n. If the truncation length is greater than the parameter length, the parameter truncation result is a complete parameter.
  orchestration_map.[N].map_param_list.[N]
    array<string>    List of parameters after mapping orchestration. This parameter is mandatory when orchestration_strategy is set to list. The list length ranges from 0 to 3000. 
    
    The value can contain 1 to 128 characters, including letters, digits, hyphens (-), and underscores (_).
  orchestration_map.[N].map_param_range.range_end
    string    Range end value. The value is a string that can be converted to an integer. After the conversion, the value of range_end ranges from 0 to 9223372036854775807. And the value of range_start cannot be greater than that of range_end.
  orchestration_map.[N].map_param_range.range_start
    string    Range start value. The value is a string that can be converted to an integer. After the conversion, the value of range_start ranges from 0 to 9223372036854775807. And the value of range_start cannot be greater than that of range_end.
  orchestration_map.[N].mapped_param_value
    string    The parameter value after orchestration can contain 1 to 128 characters, including only letters and digits. 
    
    This parameter is optional only when orchestration_strategy is set to hash, head_n, or tail_n, or is_preprocessing is set to false.
  orchestration_create_time
    string    Time when an orchestration rule was created.
  orchestration_id
    string    Orchestration rule ID.
  orchestration_update_time
    string    Time when an orchestration rule was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orchestration_create_time": "2023-07-02T12:31:23.353Z",
  "orchestration_id": "yt655e81d9cb4424bf704ef2b0ac7600",
  "orchestration_map": [
    {
      "map_param_range": {
        "range_end": "1000",
        "range_start": "1"
      },
      "mapped_param_value": "1"
    }
  ],
  "orchestration_mapped_param": {
    "mapped_param_location": "header",
    "mapped_param_name": "shared-tag",
    "mapped_param_type": "number"
  },
  "orchestration_name": "orchestration_demo_1",
  "orchestration_strategy": "range",
  "orchestration_update_time": "2023-07-02T13:31:23.353Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:domain_id. Please refer to the support documentation"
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
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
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
