# CreateOrUpdateRemediationConfiguration

This API is used to set up or update remediation configurations.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-configuration`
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
  --resource_parameter.resource_id
    required    string    body    The parameter name for passing the resource ID.
  --target_id
    required    string    body    The ID of a remediation object. If the execution method is fgs, the value is a function URN. If the execution method is rfs, the value is the name and version ID that separated by a slash (/). If the version is not specified, V 1 is used by default.
  --target_type
    required    string    body    Execution method of remediation.
  --auth_type
    optional    string    body    Authorization type for remediation configurations.
  --auth_value
    optional    string    body    Execution method of remediation.
  --automatic
    optional    boolean    body    Whether remediation is automatic.
  --maximum_attempts
    optional    integer    body    Maximum number of retries allowed within a specified period.
  --retry_attempt_seconds
    optional    integer    body    Used to avoid an infinite loop. If remediation retries exceed the limit, corresponding resources will be classified as exceptions of remediation.
  --static_parameter.[N].var_key
    optional    string    body    Parameter name.
  --static_parameter.[N].var_value
    optional    object    body    Parameter value.
  --target_project_id
    optional    string    body    Project ID. If an RFS template is used, and this parameter is left blank, the ID of the default project in CN North-Beijing4 (for regions within the Chinese mainland) or CN-Hong Kong (for regions outside of the Chinese mainland) is used. If a FunctionGraph function is used, and this parameter is left blank, the project ID is automatically set based on the function instance URN. This field is mandatory if target_region_id is specified.
  --target_region_id
    optional    string    body    Region ID. If an RFS template is used, and this parameter is left blank, the region ID of CN North-Beijing4 (for regions within the Chinese mainland) or CN-Hong Kong (for regions outside of the Chinese mainland) is used by default. If a FunctionGraph function is used, and this parameter is left blank, the region ID is automatically set based on the function instance URN.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CreateOrUpdateRemediationConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateOrUpdateRemediationConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_type": "agency",
    "auth_value": "string",
    "automatic": true,
    "maximum_attempts": 0,
    "resource_parameter": {
      "resource_id": "string"
    },
    "retry_attempt_seconds": 0,
    "static_parameter": [
      {
        "var_key": "string",
        "var_value": {}
      }
    ],
    "target_id": "string",
    "target_project_id": "string",
    "target_region_id": "string",
    "target_type": "fgs"
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CreateOrUpdateRemediationConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  automatic
    boolean    Whether remediation is automatic.
  target_type
    string    Execution method of remediation.
  target_id
    string    The ID of a remediation object. If the execution method is fgs, the value is a function URN. If the execution method is rfs, the value is the name and version ID that separated by a slash (/). If the version is not specified, V 1 is used by default.
  target_region_id
    string    Region ID. If an RFS template is used, and this parameter is left blank, the region ID of CN North-Beijing4 (for regions within the Chinese mainland) or CN-Hong Kong (for regions outside of the Chinese mainland) is used by default. If a FunctionGraph function is used, and this parameter is left blank, the region ID is automatically set based on the function instance URN. This field is mandatory if target_project_id is specified.
  target_project_id
    string    Project ID. If an RFS template is used, and this parameter is left blank, the ID of the default project in CN North-Beijing4 (for regions within the Chinese mainland) or CN-Hong Kong (for regions outside of the Chinese mainland) is used. If a FunctionGraph function is used, and this parameter is left blank, the project ID is automatically set based on the function instance URN. This field is mandatory if target_region_id is specified.
  static_parameter.[N].var_key
    string    Parameter name.
  static_parameter.[N].var_value
    object    Parameter value.
  resource_parameter.resource_id
    string    The parameter name for passing the resource ID.
  maximum_attempts
    integer    Maximum number of retries allowed within a specified period.
  retry_attempt_seconds
    integer    Used to avoid an infinite loop. If remediation retries exceed the limit, corresponding resources will be classified as exceptions of remediation.
  auth_type
    string    Authorization type for remediation configurations.
  auth_value
    string    Information of dependent service authorization.
  created_at
    string    The time when remediation configurations are set up.
  updated_at
    string    The time when remediation configurations are updated.
  created_by
    string    Creator of remediation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": "agency",
  "auth_value": "agency_for_remediation",
  "automatic": false,
  "created_at": "2024-01-17T09:39:19Z",
  "created_by": "custom",
  "maximum_attempts": 5,
  "resource_parameter": [
    {
      "resource_id": "file_prefix"
    }
  ],
  "retry_attempt_seconds": 60,
  "static_parameter": [
    {
      "var_key": "kms_id",
      "var_value": "kms12345678"
    }
  ],
  "target_id": "urn:fss:region_id:project_id:function:default:function_name:latest",
  "target_type": "fgs",
  "updated_at": "2024-01-17T09:39:19Z"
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
