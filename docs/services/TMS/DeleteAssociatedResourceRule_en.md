# DeleteAssociatedResourceRule

Disabling a specified rule by specifying setting_name and region_id

- Service: TMS (TMS)
- API Version: v1
- Request: `DELETE /v2/tms/associated-resources/rules/{{setting_name}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --setting_name
    required    string    path    Rule setting name
  --region_id
    required    array<string>    query    The set of regions where the rules to be disabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud TMS DeleteAssociatedResourceRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS DeleteAssociatedResourceRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "setting_name": "value"
  },
  "query": {
    "region_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud TMS DeleteAssociatedResourceRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errors.[N].error_code
    string    error code
  errors.[N].error_msg
    string    error message
  errors.[N].setting_name
    string    Rule setting name
  errors.[N].region_id
    string    region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "string",
      "error_msg": "string",
      "region_id": "string",
      "setting_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
