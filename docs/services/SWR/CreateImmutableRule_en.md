# CreateImmutableRule

Create an immutable tag policy

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/immutabletagrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --namespace_name
    required    string    path    Namespace name
  --scope_selectors.{*}.[N].decoration
    required    string    body    Selector match type, currently supports repoMatches
  --scope_selectors.{*}.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --scope_selectors.{*}.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --tag_selectors.[N].decoration
    required    string    body    Selector match type, currently supports repoMatches
  --tag_selectors.[N].kind
    required    string    body    Match type, currently only supports doublestar
  --tag_selectors.[N].pattern
    required    string    body    Selector match pattern, maximum length 512. Supports regular expressions. Examples include nginx-* and {repo1,repo2}, where:
    *: Matches any field without '/'.
    **: Matches any field with '/'.
    ?: Matches any single non '/' character.
    {option1,option2,...}: Matches multiple options simultaneously.
  --action
    optional    string    body    Reserved field, supports immutable
  --disabled
    optional    boolean    body    Whether the immutable rule is active, default value is false
  --priority
    optional    integer    body    Priority, default value is 0
  --scope_selectors.{*}.[N].extras
    optional    string    body    Reserved field
  --tag_selectors.[N].extras
    optional    string    body    Reserved field
  --template
    optional    string    body    Reserved field, supports immutable_template
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateImmutableRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateImmutableRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "disabled": true,
    "priority": 0,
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
hcloud SWR CreateImmutableRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Rule ID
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
