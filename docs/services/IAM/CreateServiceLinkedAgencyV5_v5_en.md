# CreateServiceLinkedAgencyV5

This API is used to create a service-linked agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/service-linked-agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --service_principal
    required    string    body    Service principal, which starts with **service.** and is followed by a string of 1 to 56 characters containing only letters, digits, and hyphens (-).
  --description
    optional    string    body    Description of a service-linked agency. The value cannot contain the following special characters: @#%&<>\\$^*
```

## Examples

```bash
hcloud IAM CreateServiceLinkedAgencyV5/v5 --cli-profile=profileName --service_principal=value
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
    string    Time when an agency or trust agency was created.
  agency.description
    string    Description of an agency or trust agency.
  agency.max_session_duration
    integer    Maximum session duration of an agency or trust agency. The default value is 3,600 seconds. The value ranges from 3,600 to 43,200.
  agency.path
    string    Resource path, which is an empty string by default. It consists of multiple character strings. Each character string must end with a slash (/) and can only contain letters, digits, and the following special characters: .,+@=_-, for example, **foo/bar/**.
  agency.agency_id
    string    Agency or trust agency ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  agency.agency_name
    string    Agency or trust agency name. The value contains 1 to 64 characters, including only letters, digits, and the following special characters: _+=,.@-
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
    "agency_id": "id",
    "agency_name": "name",
    "created_at": "2023-09-11T10:13:25.414Z",
    "description": "description",
    "max_session_duration": 3600,
    "path": "service-linked-agency/service.xxx/",
    "trust_domain_id": null,
    "trust_domain_name": null,
    "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"Service\":[\"service.xxx\"]}}]}",
    "urn": "iam::accountid:agency:service-linked-agency/service.xxx/name"
  }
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
### Error response example (HTTP 404)

```json
{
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
