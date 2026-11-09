# CountInstancesByTag

This API is used to count the number of instances with a specified tag.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --matches.[N].key
    optional    string    body    Tag key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  --not_tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --sys_tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --sys_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --tags_any.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --without_any_tag
    optional    boolean    body    Specifies any tag that is not contained. If this parameter is set to **true**, all resources without tags are queried.
    
    In this case, the tags, tags_any, not_tags, and not_tags_any fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH CountInstancesByTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH CountInstancesByTag/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH CountInstancesByTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1000
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
