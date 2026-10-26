# ListAiGuardPolicy

Query AI Guard Policy List

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description:**
    Maximum count
    **Constraints:**
    N/A
    **Value Range:**
    1-100
    **Default Value:**
    10
  --name
    optional    string    query    **Parameter Description:**
    Policy name
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --offset
    optional    integer    query    **Parameter Description:**
    Offset
    **Constraints:**
    N/A
    **Value Range:**
    0-10000
    **Default Value:**
    0
```

## Examples

```bash
hcloud WAF ListAiGuardPolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].id
    string    Policy ID
  items.[N].name
    string    Policy name
  items.[N].bind_ai_apps.[N].id
    string    AI application ID
  items.[N].bind_ai_apps.[N].name
    string    AI application name
  items.[N].create_time
    integer    Creation time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "bind_ai_apps": [
        {
          "id": "aiapp1",
          "name": "name1"
        },
        {
          "id": "aiapp2",
          "name": "name2"
        }
      ],
      "create_time": 11111111111,
      "id": "50d6d179c041409b905f53d948d10693",
      "name": "12389"
    },
    {
      "bind_ai_apps": [
        {
          "id": "aiapp1",
          "name": "name1"
        },
        {
          "id": "aiapp2",
          "name": "name2"
        }
      ],
      "create_time": 11111111111,
      "id": "50d6d179c041409b905f53d948d10693",
      "name": "12389"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
