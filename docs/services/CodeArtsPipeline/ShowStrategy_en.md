# ShowStrategy

Show Strategy Detail

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --rule_set_id
    required    string    path    Rule Set ID
  --cloud_project_id
    optional    string    query    Project ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowStrategy --cli-profile=profileName --domain_id=value --rule_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2023-09-25T19:32:14",
  "creator": "847a5317086c41798469d0868535943a",
  "id": "6cb18ee5ca1c48caa335706e0e5ee288",
  "is_valid": true,
  "name": "Create a tenant strategy",
  "rule_instances": [
    {
      "content": [
        {
          "can_modify_when_inherit": false,
          "group_name": "APITestPassRateAccessControl",
          "properties": [
            {
              "key": "apitest",
              "name": "APITestPassRate",
              "operator": "\u003e=",
              "type": "judge",
              "value": "0.5",
              "value_type": "float"
            }
          ]
        }
      ],
      "id": "80cfcff078074b8aa7951d7b67b3137b",
      "is_valid": true,
      "name": "APIRuleDyEnd",
      "plugin_id": "official_devcloud_apiTest",
      "plugin_name": "official_devcloud_apiTest",
      "plugin_version": "0.0.6",
      "type": "Gate",
      "version": "8128ca663cdc4cea9a6dc05e53ae0a55"
    }
  ],
  "update_time": "2023-10-20T17:12:41",
  "updater": "847a5317086c41798469d0868535943a",
  "version": "c0ca09cfda8a426bbdb8df4c34c4831e"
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
