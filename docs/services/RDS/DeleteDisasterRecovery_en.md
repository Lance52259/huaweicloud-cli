# DeleteDisasterRecovery

Interface for Removing the Instance DR Relationship

- Service: RDS (RDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/delete-disaster-recovery`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Languages
  --instance_id
    required    string    path    Instance ID
  --is_master
    required    boolean    body    Whether the current operation object is a primary instance
  --target_instance_id
    required    string    body    ID of the instance for which the target is to be removed.
  --target_ip
    required    string    body    Delete the data floating IP address of the target.
  --target_project_id
    required    string    body    Project ID of the detached target.
  --target_region
    required    string    body    Project ID of the detached target.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS DeleteDisasterRecovery --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS DeleteDisasterRecovery --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_master": true,
    "target_instance_id": "value",
    "target_ip": "value",
    "target_project_id": "value",
    "target_region": "value"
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
hcloud RDS DeleteDisasterRecovery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "64a5083a-d8e0-4cee-b086-5c2a776ee92d"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200005",
  "error_msg": "Parameter error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
