# ListInstanceWebhooks

List Trigger Policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/webhook/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --name
    optional    string    query    Policy name, fuzzy query
  --namespace_id
    optional    integer    query    Namespace ID
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --order_column
    optional    string    query    Sorting field, supports created_at, updated_at, name, default is created_at
  --order_type
    optional    string    query    Sorting order, supports desc, asc, default desc; order_type must be used with order_column
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceWebhooks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceWebhooks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "offset": 1,
    "order_column": "value",
    "order_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceWebhooks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].id
    integer    Webhook policy ID
  policies.[N].name
    string    Webhook policy name
  policies.[N].description
    string    Description of the webhook policy
  policies.[N].targets.[N].type
    string    Webhook type, supports http
  policies.[N].targets.[N].address
    string    Webhook address, cannot be modified
  policies.[N].targets.[N].auth_header
    string    Request headers, formatted as key1:value1;key2:value2
  policies.[N].targets.[N].skip_cert_verify
    boolean    Whether to skip certificate verification
  policies.[N].targets.[N].address_type
    string    Webhook address type, supports internal (intranet) or internet (public network). Internal must be in intranet IP format.
  policies.[N].event_types.[N]
    array<string>    Event types
  policies.[N].enabled
    boolean    Whether the policy is enabled, options are true or false
  policies.[N].namespace_id
    integer    Namespace ID
  policies.[N].namespace_name
    string    Namespace name
  policies.[N].creator
    string    Creator
  policies.[N].created_at
    string    Creation time
  policies.[N].updated_at
    string    Update time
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
    string    Reserved field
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
    string    Reserved field
  policies.[N].scope_rules.[N].repo_scope_mode
    string    Repository selection mode. Options are regular or selection. Regular is required for API calls.
  total
    integer    Total number of webhook policies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "created_at": "2021-02-18T12:05:36.218939Z ",
      "creator": "admin",
      "description": "",
      "enabled": true,
      "event_types": [
        "DELETE_ARTIFACT"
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
  ],
  "total": 1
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
