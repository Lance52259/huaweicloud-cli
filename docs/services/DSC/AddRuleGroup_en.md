# AddRuleGroup

This API is used to create a sensitive data scanning rule group using the specified rule group name and rule list.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/server/scan/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    body    Rule type, which can be built-in rule (BUILT_IN) or self-built rule (BUILT_SELF).
  --default_status
    optional    boolean    body    Whether it is a default rule group
  --group_desc
    optional    string    body    Rule group description
  --group_name
    optional    string    body    Rule group name
  --id
    optional    string    body    Rule group ID
  --rule_ids.[N]
    optional    array<string>    body    IDs of rules in the group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC AddRuleGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddRuleGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "BUILT_IN",
    "default_status": true,
    "group_desc": "string",
    "group_name": "string",
    "id": "string",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC AddRuleGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
