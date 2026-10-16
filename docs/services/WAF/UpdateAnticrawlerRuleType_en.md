# UpdateAnticrawlerRuleType

This API is used to update the protection mode for a JavaScript anti-crawler rule. Before creating a JavaScript anti-crawler rule, you need to call this API to specify the protection mode for the rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/anticrawler`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --anticrawler_type
    required    string    body    **Definition**
    Type of the JavaScript-based anti-crawler rule.
    **Constraints**
    N/A
    **Range**
     - **anticrawler_except_url**: All paths are protected except the one specified in the queried JavaScript-based anti-crawler rule.
     - **anticrawler_specific_url**: Only the path specified in queried JavaScript-based anti-crawler rule is protected.
    **Default Value**
    anticrawler_except_url
```

## Examples

```bash
hcloud WAF UpdateAnticrawlerRuleType --cli-profile=profileName --project_id=value --policy_id=value --anticrawler_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  anticrawler_type
    string    **Definition**
    Type of the JavaScript-based anti-crawler rule.
    **Constraints**
    N/A
    **Range**
     - **anticrawler_except_url**: All paths are protected except the one specified in the queried JavaScript-based anti-crawler rule.
     - **anticrawler_specific_url**: Only the path specified in queried JavaScript-based anti-crawler rule is protected.
    **Default Value**
    anticrawler_except_url
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "anticrawler_type": "anticrawler_except_url"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
