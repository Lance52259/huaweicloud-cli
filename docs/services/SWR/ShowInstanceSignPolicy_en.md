# ShowInstanceSignPolicy

Get signature policy details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace Name
  --policy_id
    required    integer    path    Policy ID
```

## Examples

```bash
hcloud SWR ShowInstanceSignPolicy --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --policy_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Signature policy ID
  name
    string    Signature policy name
  description
    string    Signature policy description
  namespace_id
    integer    Namespace ID
  namespace_name
    string    Namespace name
  trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  creator
    string    Creator
  enabled
    boolean    Whether the policy is enabled
  scope_rules.[N].tag_selectors.[N].kind
    string    Match type, currently only supports doublestar
  scope_rules.[N].tag_selectors.[N].decoration
    string    Selector match type, currently supports repoMatches
  scope_rules.[N].tag_selectors.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  scope_rules.[N].tag_selectors.[N].extras
    string    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  scope_rules.[N].scope_selectors.{*}.[N].kind
    string    Match type, currently only supports doublestar
  scope_rules.[N].scope_selectors.{*}.[N].decoration
    string    Selector match type, currently supports repoMatches
  scope_rules.[N].scope_selectors.{*}.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  scope_rules.[N].scope_selectors.{*}.[N].extras
    string    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  scope_rules.[N].repo_scope_mode
    string    Repository selection mode. Options are regular or selection. Regular is required for API calls.
  created_at
    string    Creation time
  updated_at
    string    Update time
  signature_algorithm
    string    Signing algorithm. For KMS, the key algorithm EC_P256 corresponds to ECDSA_SHA_256, EC_P384 corresponds to ECDSA_SHA_384, and SM2 corresponds to SM2DSA_SM3.
  signature_key
    string    Signature algorithm key ID
  signature_method
    string    Image signing method
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-11-19T02:58:54.809Z",
  "creator": "admin",
  "description": "",
  "enabled": true,
  "id": 1,
  "name": "test-abc",
  "namespace_id": 1,
  "scope_rules": [
    {
      "scope_selectors": {
        "repository": [
          {
            "decoration": "repoMatches",
            "kind": "doublestar",
            "pattern": "**"
          }
        ]
      },
      "tag_selectors": [
        {
          "decoration": "matches",
          "kind": "doublestar",
          "pattern": "**"
        }
      ]
    }
  ],
  "trigger": {
    "type": "manual"
  },
  "updated_at": "2020-11-19T02:58:54.809Z"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
