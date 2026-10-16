# ListImmutableRules

Get a list of immutable tag policies

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/immutabletagrules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SWR ListImmutableRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListImmutableRules --skeleton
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
    "namespace_id": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListImmutableRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
