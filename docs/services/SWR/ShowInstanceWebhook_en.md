# ShowInstanceWebhook

Get Trigger Policy Details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/webhook/policies/{{policy_id}}`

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
    required    integer    path    Trigger Policy ID
```

## Examples

```bash
hcloud SWR ShowInstanceWebhook --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --policy_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Webhook policy ID
  name
    string    Webhook policy name
  description
    string    Description of the webhook policy
  targets.[N].type
    string    Webhook type, supports http
  targets.[N].address
    string    Webhook address, cannot be modified
  targets.[N].auth_header
    string    Request headers, formatted as key1:value1;key2:value2
  targets.[N].skip_cert_verify
    boolean    Whether to skip certificate verification
  targets.[N].address_type
    string    Webhook address type, supports internal (intranet) or internet (public network). Internal must be in intranet IP format.
  event_types.[N]
    array<string>    Event types
  enabled
    boolean    Whether the policy is enabled, options are true or false
  namespace_id
    integer    Namespace ID
  namespace_name
    string    Namespace name
  creator
    string    Creator
  created_at
    string    Creation time
  updated_at
    string    Update time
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
    string    Reserved field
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
    string    Reserved field
  scope_rules.[N].repo_scope_mode
    string    Repository selection mode. Options are regular or selection. Regular is required for API calls.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2021-02-18T12:05:36.218939Z ",
  "creator": "admin",
  "description": "",
  "enabled": true,
  "event_types": [
    "PUSH_ARTIFACT"
  ],
  "id": 39,
  "name": "te3st123",
  "namespace_id": 1,
  "namespace_name": "library",
  "scope_rules": [
    {
      "repo_scope_mode": "regular",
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
      ]
    }
  ],
  "targets": [
    {
      "address": "https://baidu.com",
      "address_type": "internet",
      "auth_header": "key:value",
      "skip_cert_verify": false,
      "type": "http"
    }
  ],
  "updated_at": "2021-02-18T12:05:36.218939Z"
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
