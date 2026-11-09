# CreateAgencyV5

This API is used to create a trust agency.

> Trust agencies can only have identity policies attached, and are only compatible with cloud services that support identity policies. For details, see [[Cloud Services for Using Identity Policies and Trust Agencies](https://support.huaweicloud.com/en-us/productdesc-iam/iam_01_1224.html)](tag:hws)[[Cloud Services for Using Identity Policies and Trust Agencies](https://support.huaweicloud.com/intl/en-us/productdesc-iam/iam_01_1224.html)](tag:hws_hk)[[Cloud Services for Using Identity Policies and Trust Agencies](https://support.huaweicloud.com/eu/productdesc-iam/iam_01_1224.html)](tag:hws_eu)["Cloud Services for Using Identity Policies and Trust Agencies" in the *Identity and Access Management User Guide*](tag:fcs,fcs_vm,ctc,hws_test,g42,tm).

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_name
    required    string    body    Trust agency name. The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), and the following special characters are allowed: _+=,.@
  --trust_policy
    required    string    body    JSON format of the policy document of a trust agency's trust policy. Characters =, <, >, (, ), and | are special characters in the grammar and are not included in trust policies.
    
    The question mark (?) following an element indicates that the element is optional, for example, **sid_block?**.
    
    The vertical bar (|) separates options, and the parentheses enclose the options, for example, **("Allow" | "Deny")**.
    
    When an element allows more than one value, use commas (,), and ellipsis (...), for example, **[ <policy_statement>, <policy_statement>, ... ]**.
    
    The following listing describes the trust policy language grammar:
    ```
    policy = {
      <version_block>,
      <statement_block>
    }
    
    <version_block> = "Version" : ("5.0")
    
    <statement_block> = "Statement" : [ <policy_statement>, <policy_statement>, ... ]
    
    <policy_statement> = {
      <sid_block?>,
      <principal_block>,
      <effect_block>,
      <action_block>,
      <resource_block?>,
      <condition_block?>
    }
    
    <sid_block> = "Sid" : <sid_string>
    
    <principal_block> = ("Principal" | "NotPrincipal") : <principal_map>
    
    <principal_map> = { <principal_map_entry>, <principal_map_entry>, ... }
    
    <principal_map_entry> = ("IAM" | "Service" | "Identity_provider") : [ <principal_id_string>, ... | <service_principal_string>, ... | <identity_provider_principal_string>, ... ]
    
    <effect_block> = "Effect" : ("Allow" | "Deny")
    
    <action_block> = ("Action" | "NotAction") : [ <action_string>, <action_string>, ... ]
    
    <resource_block> = ("Resource" | "NotResource") : [ <resource_string>, <resource_string>, ... ]
    
    <condition_block> = "Condition" : { <condition_map> }
    
    <condition_map> = {
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      ...
    }
    
    <condition_value_list> = ( <condition_value> | [ <condition_value>, <condition_value>, ... ] )
    
    <condition_value> = "string"
    ```
  --description
    optional    string    body    Description of the trust agency. The value is a string that can contain up to 1,000 characters. By default, the value is an empty string.
  --max_session_duration
    optional    integer    body    Maximum session duration of a trust agency. The value ranges from 3,600 to 43,200. The default value is 3,600 seconds.
  --path
    optional    string    body    Resource path, which is an empty string by default. It consists of multiple character strings. Each character string must end with a slash (/) and can only contain letters, digits, and the following special characters: .,+@=_-, for example, **foo/bar/**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateAgencyV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateAgencyV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "description": "string",
    "max_session_duration": 0,
    "path": "string",
    "trust_policy": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateAgencyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  agency.urn
    string    Uniform resource name.
  agency.trust_policy
    string    JSON format of the policy document of a trust agency's trust policy. Characters =, <, >, (, ), and | are special characters in the grammar and are not included in trust policies.
    
    The question mark (?) following an element indicates that the element is optional, for example, **sid_block?**.
    
    The vertical bar (|) separates options, and the parentheses enclose the options, for example, **("Allow" | "Deny")**.
    
    When an element allows more than one value, use commas (,), and ellipsis (...), for example, **[ <policy_statement>, <policy_statement>, ... ]**.
    
    The following listing describes the trust policy language grammar:
    ```
    policy = {
      <version_block>,
      <statement_block>
    }
    
    <version_block> = "Version" : ("5.0")
    
    <statement_block> = "Statement" : [ <policy_statement>, <policy_statement>, ... ]
    
    <policy_statement> = {
      <sid_block?>,
      <principal_block>,
      <effect_block>,
      <action_block>,
      <resource_block?>,
      <condition_block?>
    }
    
    <sid_block> = "Sid" : <sid_string>
    
    <principal_block> = ("Principal" | "NotPrincipal") : <principal_map>
    
    <principal_map> = { <principal_map_entry>, <principal_map_entry>, ... }
    
    <principal_map_entry> = ("IAM" | "Service" | "Identity_provider") : [ <principal_id_string>, ... | <service_principal_string>, ... | <identity_provider_principal_string>, ... ]
    
    <effect_block> = "Effect" : ("Allow" | "Deny")
    
    <action_block> = ("Action" | "NotAction") : [ <action_string>, <action_string>, ... ]
    
    <resource_block> = ("Resource" | "NotResource") : [ <resource_string>, <resource_string>, ... ]
    
    <condition_block> = "Condition" : { <condition_map> }
    
    <condition_map> = {
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      ...
    }
    
    <condition_value_list> = ( <condition_value> | [ <condition_value>, <condition_value>, ... ] )
    
    <condition_value> = "string"
    ```
  agency.created_at
    string    Time when a trust agency is created.
  agency.description
    string    Description of a trust agency.
  agency.max_session_duration
    integer    Maximum session duration of a trust agency. The value ranges from 3,600 to 43,200. The default value is 3,600 seconds.
  agency.path
    string    Resource path, which is an empty string by default. It consists of multiple character strings. Each character string must end with a slash (/) and can only contain letters, digits, and the following special characters: .,+@=_-, for example, **foo/bar/**.
  agency.agency_id
    string    Trust agency ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  agency.agency_name
    string    Trust agency name. The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), and the following special characters are allowed: _+=,.@
  agency.trust_domain_id
    string    Delegated account ID, which is only in agencies but not in trust agencies.
  agency.trust_domain_name
    string    Delegated account name, which is only in agencies but not in trust agencies.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "agency": {
    "agency_id": "string",
    "agency_name": "name",
    "created_at": "2023-09-21T01:17:19.590Z",
    "description": "description",
    "max_session_duration": 3600,
    "path": "",
    "trust_domain_id": null,
    "trust_domain_name": null,
    "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"xxx\"]}}]}",
    "urn": "iam::accountid:agency:name"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
