# UpdateTrustPolicyV5

This API is used to modify the trust policy of a trust agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/agencies/{{agency_id}}/trust-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Trust agency ID. The value must contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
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
```

## Examples

```bash
hcloud IAM UpdateTrustPolicyV5/v5 --cli-profile=profileName --agency_id=value --trust_policy=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
