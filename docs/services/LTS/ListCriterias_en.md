# ListCriterias

Get Quick Queries

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/topics/{{topic_id}}/search-criterias`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies the group ID of the log group to which the log stream to be queried belongs. Generally, the value is a string of 36 characters.
    
    Default value: None
    
    Minimum length: 36
    
    Maximum length: 36
  --topic_id
    required    string    path    Log stream ID.
  --search_type
    optional    string    query    Original log file: ORIGINALLOG
    Visualization log: Visualization
```

## Examples

```bash
hcloud LTS ListCriterias --cli-profile=profileName --project_id=value --group_id=value --topic_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "search_criterias": [
    {
      "criteria": "content : 1234567891234567891234567891234567891234567891234567891234567894",
      "id": "0eb379f5-f847-4d25-ba89-05967bf1bae3",
      "name": "Create a number",
      "search_type": "ORIGINALLOG"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0208",
    "details": "The log stream does not existed"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0203",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
