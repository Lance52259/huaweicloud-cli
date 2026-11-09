# ValidateDictionary

This API is used to check whether the dictionary that meets a given condition exists. Only the dictionary name and code can be used as conditions.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/validate-dictionaries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --code
    optional    string    query    Dictionary code to check. Exact match is used.
  --name
    optional    string    query    Dictionary name to check. Exact match is used.
```

## Examples

```bash
hcloud ROMA ValidateDictionary --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Dictionary code.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  name
    string    Dictionary name.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "name": "MyDict"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
