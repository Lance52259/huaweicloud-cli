# UpgradeDbVersionNew

This API is used to upgrade a minor version of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --is_delayed
    optional    boolean    body    Whether to delay the upgrade until the maintenance window.
     Value range:
     - **true**: Delay the upgrade. The instance will be upgraded during the specified maintenance window.
     - **false**: Upgrade the instance immediately (default value).
  --second_switch
    optional    boolean    body    Only takes effect for RDS for MySQL. Whether to switchover second time to ensure that the availability zones of the primary and standby node remain unchanged.
    Value range:
    - **true**: Default choice. Ensure that the availability zones of the primary and standby node remain unchanged.
    - **false**: the availability zones of the primary and standby node would changed which is suitable for customers who are sensitive to instance stability.
  --support_rollback
    optional    boolean    body    **Description**：
    Whether rollback is supported after a successful upgrade.
    
    **Constraints**：
    This configuration takes effect only for RDS for MySQL 8.0 and 5.7 instances.
    
    **Value range**：
    - **true**: Rollback is supported after a successful minor version upgrade. The upgrade duration will increase. After the upgrade is complete, the instance enters the observation state, during which the database can be read and written. If everything is correct, you need to confirm that the upgrade is complete. If a problem occurs, you can roll back to the original minor version.
    - **false**: Rollback is not supported after a minor version upgrade.
    
    **Default value**：
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpgradeDbVersionNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpgradeDbVersionNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_delayed": true,
    "second_switch": true,
    "support_rollback": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS UpgradeDbVersionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94"
}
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
