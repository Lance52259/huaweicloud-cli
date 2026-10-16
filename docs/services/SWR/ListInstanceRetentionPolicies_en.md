# ListInstanceRetentionPolicies

Get list of retention policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/retention/policies`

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
  --name
    optional    string    query    Retention policy name
  --namespace_id
    optional    integer    query    Namespace ID
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

1. Run `hcloud SWR ListInstanceRetentionPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRetentionPolicies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "namespace_id": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListInstanceRetentionPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of policies
  retentions.[N].id
    integer    Aging policy ID
  retentions.[N].algorithm
    string    Algorithm
  retentions.[N].rules.[N].id
    integer    -
  retentions.[N].rules.[N].priority
    integer    Reserved field, currently only supports 0
  retentions.[N].rules.[N].disabled
    boolean    Whether to disable this rule
  retentions.[N].rules.[N].action
    string    Reserved field, currently only supports retain
  retentions.[N].rules.[N].template
    string    Rule template type, values include: latestPulledN, latestPushedK, nDaysSinceLastPush, nDaysSinceLastPull
  retentions.[N].rules.[N].params.{*}
    object    Parameters for the retention method, used in conjunction with the template, refer to the request example
  retentions.[N].rules.[N].tag_selectors.[N].kind
    string    Match type, currently only supports doublestar
  retentions.[N].rules.[N].tag_selectors.[N].decoration
    string    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  retentions.[N].rules.[N].tag_selectors.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  retentions.[N].rules.[N].tag_selectors.[N].extras
    string    Reserved field
  retentions.[N].rules.[N].scope_selectors.{*}.[N].kind
    string    Match type, currently only supports doublestar
  retentions.[N].rules.[N].scope_selectors.{*}.[N].decoration
    string    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  retentions.[N].rules.[N].scope_selectors.{*}.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  retentions.[N].rules.[N].scope_selectors.{*}.[N].extras
    string    Reserved field
  retentions.[N].rules.[N].repo_scope_mode
    string    Repository selection mode, frontend usage, options are regular or selection
  retentions.[N].trigger.type
    string    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  retentions.[N].trigger.trigger_settings.cron
    string    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
  retentions.[N].enabled
    boolean    Whether the policy is enabled
  retentions.[N].name
    string    Policy name
  retentions.[N].namespace_id
    integer    Namespace ID
  retentions.[N].namespace_name
    string    Namespace name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "retentions": [
    {
      "algorithm": "or",
      "enabled": true,
      "id": 34,
      "name": "abc",
      "namespace_id": 51,
      "namespace_name": "abc",
      "rules": [
        {
          "action": "retain",
          "disabled": false,
          "id": 0,
          "params": {
            "latestPulledN": 111
          },
          "priority": 0,
          "repo_scope_mode": "regular",
          "scope_selectors": {
            "repository": [
              {
                "decoration": "repoMatches",
                "extras": "",
                "kind": "doublestar",
                "pattern": "abc"
              }
            ]
          },
          "tag_selectors": [
            {
              "decoration": "matches",
              "extras": "",
              "kind": "doublestar",
              "pattern": "abc"
            }
          ],
          "template": "latestPulledN"
        }
      ],
      "trigger": {
        "trigger_settings": {
          "cron": "0 19 14 * * ?"
        },
        "type": "scheduled"
      }
    }
  ],
  "total": 3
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
