# ShowUpgradeDbMajorVersionStatus

Query the major version check status or upgrade status.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/major-version/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Instance ID
  --action
    required    string    query    |- Status to be queried. check: Query the status of the pre-upgrade check. upgrade: Queries the upgrade status of the board.
```

## Examples

```bash
hcloud RDS ShowUpgradeDbMajorVersionStatus --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\t\"status\": \"success \",\n\"target_version\": \"14.4.1\",\n\"start_time\":\"2023-03-06T02:33:49+0800\",\n\"detail\": \" detail\": \"2023-03-06 18:33:26 --- pg_upgrade check task \t\t\t\t begin\\n2023-03-06 18:34:40 --- pg_upgrade check on master: \t\t\t [user_check_report]User check success \"\n}"
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
