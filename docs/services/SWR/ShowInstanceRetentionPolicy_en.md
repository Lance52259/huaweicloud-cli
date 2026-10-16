# ShowInstanceRetentionPolicy

Get retention policy details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}`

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
    required    integer    path    Retention Policy ID
```

## Examples

```bash
hcloud SWR ShowInstanceRetentionPolicy --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --policy_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Aging policy ID
  algorithm
    string    Algorithm
  rules.[N].id
    integer    -
  rules.[N].priority
    integer    Reserved field, currently only supports 0
  rules.[N].disabled
    boolean    Whether to disable this rule
  rules.[N].action
    string    Reserved field, currently only supports retain
  rules.[N].template
    string    Rule template type, values include: latestPulledN, latestPushedK, nDaysSinceLastPush, nDaysSinceLastPull
  rules.[N].params.{*}
    object    Parameters for the retention method, used in conjunction with the template, refer to the request example
  rules.[N].tag_selectors.[N].kind
    string    Match type, currently only supports doublestar
  rules.[N].tag_selectors.[N].decoration
    string    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  rules.[N].tag_selectors.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  rules.[N].tag_selectors.[N].extras
    string    Reserved field
  rules.[N].scope_selectors.{*}.[N].kind
    string    Match type, currently only supports doublestar
  rules.[N].scope_selectors.{*}.[N].decoration
    string    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  rules.[N].scope_selectors.{*}.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  rules.[N].scope_selectors.{*}.[N].extras
    string    Reserved field
  rules.[N].repo_scope_mode
    string    Repository selection mode, frontend usage, options are regular or selection
  trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  enabled
    boolean    Whether the policy is enabled
  name
    string    Policy name
  namespace_id
    integer    Namespace ID
  namespace_name
    string    Namespace name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "algorithm": "or",
  "enabled": true,
  "id": 36,
  "name": "test-create",
  "namespace_id": 95,
  "namespace_name": "ccc",
  "rules": [
    {
      "action": "retain",
      "disabled": false,
      "id": 0,
      "params": {
        "latestPushedK": 5
      },
      "priority": 0,
      "scope_selectors": {
        "repository": [
          {
            "decoration": "repoMatches",
            "extras": "",
            "kind": "doublestar",
            "pattern": "**"
          }
        ]
      },
      "tag_selectors": [
        {
          "decoration": "matches",
          "extras": "",
          "kind": "doublestar",
          "pattern": "**"
        }
      ],
      "template": "latestPushedK"
    }
  ],
  "trigger": {
    "trigger_settings": {
      "cron": "0 5 5 * * ?"
    },
    "type": "scheduled"
  }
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
