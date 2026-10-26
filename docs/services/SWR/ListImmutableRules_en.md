# ListImmutableRules

Get a list of immutable tag policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/immutabletagrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --namespace_id
    optional    integer    query    Namespace ID
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListImmutableRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListImmutableRules --skeleton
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
    "namespace_id": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListImmutableRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  immutable_rules.[N].id
    integer    Immutable rule ID
  immutable_rules.[N].namespace_id
    integer    -
  immutable_rules.[N].namespace_name
    string    -
  immutable_rules.[N].priority
    integer    -
  immutable_rules.[N].disabled
    boolean    Whether the immutable rule is active
  immutable_rules.[N].action
    string    Reserved field, only supports immutable
  immutable_rules.[N].template
    string    Reserved field, only supports immutable_template
  immutable_rules.[N].tag_selectors.[N].kind
    string    Match type, currently only supports doublestar
  immutable_rules.[N].tag_selectors.[N].decoration
    string    Selector match type, currently supports repoMatches
  immutable_rules.[N].tag_selectors.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  immutable_rules.[N].tag_selectors.[N].extras
    string    Reserved field
  immutable_rules.[N].scope_selectors.{*}.[N].kind
    string    Match type, currently only supports doublestar
  immutable_rules.[N].scope_selectors.{*}.[N].decoration
    string    Selector match type, currently supports repoMatches
  immutable_rules.[N].scope_selectors.{*}.[N].pattern
    string    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  immutable_rules.[N].scope_selectors.{*}.[N].extras
    string    Reserved field
  total
    integer    Total number of immutable rules
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "immutable_rules": [
    {
      "action": "immutable",
      "disabled": false,
      "id": 1,
      "namespace_id": 1,
      "namespace_name": "test",
      "priority": "0",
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
      "template": "immutable_template"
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
