# ShowRiskInfo

kernel version risk warning

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/show-risk-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID。
```

## Examples

```bash
hcloud DDM ShowRiskInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"risks\": [\n    {\n      \"instance_id\": \"d697f4a676d64e68a323711e559b021din09\",\n      \"engine_name\": \"ddm\",\n      \"engine_version\": \"3.1.3.0\",\n      \"level\": 1,\n      \"suggest\": \"In occasional scenarios, the MySQL client fails to correctly terminate queries. It is recommended to upgrade to the stable version 3.1.0.7 during off-peak business hours。\",\n      \"influence\": \"During DDM instance upgrades, a multi-node rolling upgrade strategy is used, which may cause second-level connection disruptions on the business side. It is recommended to perform the upgrade during off-peak business hours and ensure that your application has an automatic reconnection mechanism。\",\n      \"guidance\": \"https://support.huaweicloud.com/usermanual-ddm/ddm_06_0042.html\",\n      \"service_impact_duration: \"The duration of connection disruptions is less than 60 seconds under normal business load。\",\n      \"upgrade_duration\": \"The duration of the upgrade is related to the number of instance nodes. It takes approximately 5 minutes to upgrade a single node。\"\n    }\n  ]\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
