# ShowProjectStrategy

Show Project Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rule-sets/{{rule_set_id}}/gray/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_set_id
    required    string    path    Rule Set ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowProjectStrategy --cli-profile=profileName --project_id=value --rule_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-11-14T16:12:12",
  "creator": "system",
  "id": "f9228e23118c4fa5a9c86493ea0cffc2",
  "is_valid": true,
  "name": "SystemRuleSet",
  "rule_instances": [
    {
      "content": [
        {
          "can_modify_when_inherit": true,
          "group_name": "APITestPassRateAccessControl",
          "properties": [
            {
              "key": "apitest",
              "name": "APITestPassRate",
              "operator": "\u003e=",
              "type": "judge",
              "value": "1.0",
              "value_type": "float"
            }
          ]
        }
      ],
      "id": "ee207826d1773f9122857474af314e48",
      "is_valid": false,
      "name": "APITestPassRateAccessControl",
      "plugin_id": "official_devcloud_apiTest",
      "plugin_name": "official_devcloud_apiTest",
      "plugin_version": "0.0.1",
      "type": "Gate",
      "version": "90cd646fa8cd7f91d38e592dbb76a62e"
    }
  ],
  "update_time": "2023-03-13T20:40:56",
  "updater": "system",
  "version": "ace33a17a73442e398fedc123d047da2"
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
