# UpdateInstanceSignPolicy

Update signature policy

- Service: SWR (SWR)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}`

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
  --enabled
    required    boolean    body    Whether the policy is enabled
  --name
    required    string    body    Signature policy name, consisting of letters, Chinese characters, digits, underscores (_), or hyphens (-), with a length of 1-256 characters.
  --scope_rules.[N].repo_scope_mode
    required    string    body    Repository selection mode. Options are regular or selection. Regular is required for API calls.
  --scope_rules.[N].scope_selectors.{*}.[N].decoration
    required    string    body    Selector match type, currently supports repoMatches
  --scope_rules.[N].scope_selectors.{*}.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --scope_rules.[N].scope_selectors.{*}.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --scope_rules.[N].tag_selectors.[N].decoration
    required    string    body    Selector match type, currently supports repoMatches
  --scope_rules.[N].tag_selectors.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --scope_rules.[N].tag_selectors.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --signature_algorithm
    required    string    body    Signing algorithm. For KMS, the key algorithm EC_P256 corresponds to ECDSA_SHA_256, EC_P384 corresponds to ECDSA_SHA_384, and SM2 corresponds to SM2DSA_SM3.
  --signature_key
    required    string    body    Signing key
  --signature_method
    required    string    body    Signing method, supports KMS
  --trigger.type
    required    string    body    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  --description
    optional    string    body    Description of the signature policy
  --scope_rules.[N].scope_selectors.{*}.[N].extras
    optional    string    body    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  --scope_rules.[N].tag_selectors.[N].extras
    optional    string    body    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  --trigger.trigger_settings.cron
    optional    string    body    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
```

## Examples

1. Run `hcloud SWR UpdateInstanceSignPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInstanceSignPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enabled": true,
    "name": "value",
    "scope_rules": [
      {
        "repo_scope_mode": "value",
        "scope_selectors": {
          "{*}": [
            {
              "decoration": "value",
              "extras": "value",
              "kind": "value",
              "pattern": "value"
            }
          ]
        },
        "tag_selectors": [
          {
            "decoration": "value",
            "extras": "value",
            "kind": "value",
            "pattern": "value"
          }
        ]
      }
    ],
    "signature_algorithm": "value",
    "signature_key": "value",
    "signature_method": "value",
    "trigger": {
      "trigger_settings": {
        "cron": "value"
      },
      "type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInstanceSignPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
