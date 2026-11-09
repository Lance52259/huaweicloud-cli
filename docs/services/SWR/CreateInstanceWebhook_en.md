# CreateInstanceWebhook

Create Trigger Policy

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/webhook/policies`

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
  --enabled
    required    boolean    body    Whether the policy is enabled
  --event_types.[N]
    required    array<string>    body    Event types that trigger the policy, currently supports PUSH_ARTIFACT
  --name
    required    string    body    Webhook policy name, consisting of letters, Chinese characters, digits, underscores (_), or hyphens (-), with a length of 1-256 characters.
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
  --targets.[N].address
    required    string    body    Webhook address, cannot be modified
  --targets.[N].address_type
    required    string    body    Webhook address type, supports internal (intranet) or internet (public network). Internal must be in intranet IP format.
  --targets.[N].type
    required    string    body    Webhook type, supports http
  --description
    optional    string    body    Description of the webhook policy
  --scope_rules.[N].scope_selectors.{*}.[N].extras
    optional    string    body    Reserved field
  --scope_rules.[N].tag_selectors.[N].extras
    optional    string    body    Reserved field
  --targets.[N].auth_header
    optional    string    body    Request headers, formatted as key1:value1;key2:value2
  --targets.[N].skip_cert_verify
    optional    boolean    body    Whether to skip certificate verification
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstanceWebhook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceWebhook --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "enabled": true,
    "event_types": [
      {}
    ],
    "name": "string",
    "scope_rules": [
      {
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
        ]
      }
    ],
    "targets": [
      {
        "address": "string",
        "address_type": "string",
        "auth_header": "string",
        "skip_cert_verify": true,
        "type": "string"
      }
    ]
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
hcloud SWR CreateInstanceWebhook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Webhook policy ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 34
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
