# ShowRule

Show Rule Detail

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/rules/{{rule_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --rule_id
    required    string    path    Rule ID
  --cloud_project_id
    optional    string    query    Project ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowRule --cli-profile=profileName --domain_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
    {
      "can_modify_when_inherit": true,
      "group_name": "MavenUnitTest",
      "properties": [
        {
          "key": "build.PassRatio",
          "name": "PassRatio",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        },
        {
          "key": "build.TotalCases",
          "name": "TotalCases",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        },
        {
          "key": "build.CoverageRatio",
          "name": "CoverageRatio",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        }
      ]
    }
  ],
  "create_time": "2023-10-20T10:30:20",
  "creator": "847a5317086c41798469d0868535943a",
  "id": "865b4c2d616b46ab890fff056a6f7e05",
  "name": "CreateRule-20231020103003",
  "plugin_id": "official_devcloud_cloudBuild",
  "plugin_name": "official_devcloud_cloudBuild",
  "plugin_version": "0.0.15",
  "type": "Build",
  "update_time": "2023-10-20T10:30:20",
  "updater": "847a5317086c41798469d0868535943a",
  "version": "e2db2a63b3064252874b1b5a8571e2be"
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
