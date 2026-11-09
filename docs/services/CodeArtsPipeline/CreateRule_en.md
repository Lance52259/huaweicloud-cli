# CreateRule

CreateRule

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v2/{{domain_id}}/rules/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --content.[N].group_name
    required    string    body    **Definition:**
    Group name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].key
    required    string    body    **Definition:**
    Attribute key.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].name
    required    string    body    **Definition:**
    Displayed name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].type
    required    string    body    **Definition:**
    Type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].value
    required    string    body    **Definition:**
    Attribute value.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].value_type
    required    string    body    **Definition:**
    Data type.
    **Constraints**:
    N/A
    **Value range**:
    - **float**: numeric type
    - **string**: string type.
    **Default value**:
    N/A
  --layout_content
    required    string    body    **Definition:**
    Layout content.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    required    string    body    **Definition:**
    Rule name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --type
    required    string    body    **Definition**:
    Type of the rule to be created.
    **Constraints**:
    N/A
    **Value range**:
    - **Build**.
    - **Gate**.
    - **Deploy**.
    - **Test**.
    - **Normal**.
    **Default value**:
    N/A
  --content.[N].can_modify_when_inherit
    optional    boolean    body    **Definition:**
    Whether the threshold of the inherited sub-policy can be modified.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --content.[N].properties.[N].is_valid
    optional    boolean    body    **Definition:**
    Attribute enabled or not.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: enabled.
    - **false**: disabled.
    **Default value**:
    **false**.
  --content.[N].properties.[N].operator
    optional    string    body    **Definition:**
    Comparison operator.
    **Constraints**:
    N/A
    **Value range**:
    - **=**: equal to.
    - **>**: greater than.
    - **<**: less than.
    - **>=**: greater than or equal to.
    - **<=**: less than or equal to.
    - **!=**: not equal to.
    - **in**: included.
    - **not in**: not included.
    **Default value**:
    N/A
  --plugin_id
    optional    string    body    **Definition**:
    Extension ID. Obtain the ID by calling the API for [querying the extension details](ShowPluginVersion.xml). **unique_id** indicates extension ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --plugin_name
    optional    string    body    **Definition:**
    Extension name.
    **Constraints**:
    Enter only letters, digits, hyphens (-), and underscores (_).
    **Value range**:
    1 to 50 characters.
    **Default value**:
    N/A
  --plugin_version
    optional    string    body    **Definition:**
    Extension version number.
    **Constraints**:
    The value must be in the format of *x.xx.xx*, where *x* is a number ranging from 0 to 99. *xx* indicates the number following the dot (.). Each *xx* can be a one-digit or two-digit number.
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline CreateRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreateRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": [
      {
        "can_modify_when_inherit": true,
        "group_name": "Version threshold configuration.",
        "properties": [
          {
            "is_valid": true,
            "key": "suggestion",
            "name": "Suggestions.",
            "operator": "=, \u003e, \u003c, \u003e=, \u003c=, !=, in, and not in",
            "type": "judge | config",
            "value": 0,
            "value_type": "float | string"
          }
        ]
      }
    ],
    "layout_content": "value",
    "name": "value",
    "plugin_id": "6335a8d0xxxxxxxxecd9d53f84",
    "plugin_name": "findbugs",
    "plugin_version": "0.1.1",
    "type": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule_id": "2965ed53fe804115816b781ab20fef3c",
  "status": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
