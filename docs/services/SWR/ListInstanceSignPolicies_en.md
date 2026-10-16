# ListInstanceSignPolicies

Get list of signature policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/signature/policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

```bash
hcloud SWR ListInstanceSignPolicies --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].id
    integer    Signature policy ID
  policies.[N].name
    string    Signature policy name
  policies.[N].description
    string    Signature policy description
  policies.[N].namespace_id
    integer    Namespace ID
  policies.[N].namespace_name
    string    Namespace name
  policies.[N].trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  policies.[N].trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  policies.[N].creator
    string    Creator
  policies.[N].enabled
    boolean    Whether the policy is enabled
  policies.[N].scope_rules.[N].tag_selectors.[N].kind
    string    Match type, currently only supports doublestar
  policies.[N].scope_rules.[N].tag_selectors.[N].decoration
    string    Selector match type, currently supports repoMatches
  policies.[N].scope_rules.[N].tag_selectors.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  policies.[N].scope_rules.[N].tag_selectors.[N].extras
    string    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].kind
    string    Match type, currently only supports doublestar
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].decoration
    string    Selector match type, currently supports repoMatches
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].extras
    string    Reserved field. For unsigned artifacts, pass {"untagged":true} in image signing policies.
  policies.[N].scope_rules.[N].repo_scope_mode
    string    Repository selection mode. Options are regular or selection. Regular is required for API calls.
  policies.[N].created_at
    string    Creation time
  policies.[N].updated_at
    string    Update time
  policies.[N].signature_algorithm
    string    Signing algorithm. For KMS, the key algorithm EC_P256 corresponds to ECDSA_SHA_256, EC_P384 corresponds to ECDSA_SHA_384, and SM2 corresponds to SM2DSA_SM3.
  policies.[N].signature_key
    string    Signature algorithm key ID
  policies.[N].signature_method
    string    Image signing method
  total
    integer    Total number of signature policies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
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
  ],
  "total": 2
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
