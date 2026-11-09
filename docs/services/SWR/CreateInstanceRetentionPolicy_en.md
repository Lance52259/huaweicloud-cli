# CreateInstanceRetentionPolicy

Create retention policy

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace Name
  --algorithm
    required    string    body    Algorithm, currently only supports OR
  --enabled
    required    boolean    body    Whether to enable or disable all retention rules
  --name
    required    string    body    Policy name, consisting of letters, Chinese characters, digits, underscores (_), or hyphens (-), with a length of 1-256 characters.
  --rules.[N].action
    required    string    body    Reserved field, currently only supports retain
  --rules.[N].params.{*}
    required    object    body    Parameters for the retention method, used in conjunction with the template, refer to the request example
  --rules.[N].priority
    required    integer    body    Priority, reserved field, default value is 0
  --rules.[N].repo_scope_mode
    required    string    body    Repository selection mode, frontend usage, options are regular or selection
  --rules.[N].scope_selectors.{*}.[N].decoration
    required    string    body    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  --rules.[N].scope_selectors.{*}.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --rules.[N].scope_selectors.{*}.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --rules.[N].tag_selectors.[N].decoration
    required    string    body    Selector match type. For repository selectors, options are repoMatches. For artifact version selectors, options are matches or excludes
  --rules.[N].tag_selectors.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --rules.[N].tag_selectors.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --rules.[N].template
    required    string    body    Rule template type, values include: latestPulledN, latestPushedK, nDaysSinceLastPush, nDaysSinceLastPull
  --trigger.type
    required    string    body    Trigger type. For aging rules, supports manual (manual) and scheduled (scheduled + manual). For synchronization policies, supports manual (manual), scheduled (scheduled + manual), and event-based (event-based + manual).For image signing policies, supports manual (manual), event-based (event-based + manual).
  --rules.[N].disabled
    optional    boolean    body    Whether to disable this rule
  --rules.[N].scope_selectors.{*}.[N].extras
    optional    string    body    Reserved field
  --rules.[N].tag_selectors.[N].extras
    optional    string    body    Reserved field
  --trigger.trigger_settings.cron
    optional    string    body    Schedule settings, cron format '* * * * * *'. Cron is based on UTC time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstanceRetentionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceRetentionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "algorithm": "string",
    "enabled": true,
    "name": "string",
    "rules": [
      {
        "action": "string",
        "disabled": true,
        "params": {
          "{*}": "value"
        },
        "priority": 0,
        "repo_scope_mode": "string",
        "scope_selectors": {
          "{*}": [
            {
              "decoration": "string",
              "extras": "string",
              "kind": "string",
              "pattern": "string"
            }
          ]
        },
        "tag_selectors": [
          {
            "decoration": "string",
            "extras": "string",
            "kind": "string",
            "pattern": "string"
          }
        ],
        "template": "string"
      }
    ],
    "trigger": {
      "trigger_settings": {
        "cron": "string"
      },
      "type": "manual"
    }
  },
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateInstanceRetentionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Namespace ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 1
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
