# ModifyDbAgentJob

This API is used to modify an agent job for a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/db-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --job_id
    required    string    path    Job ID.
  --profile_id
    required    string    body    Profile ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ModifyDbAgentJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyDbAgentJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "profile_id": "value"
  },
  "path": {
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ModifyDbAgentJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_type": "snapshot",
  "is_enabled": true,
  "is_exist_failure": true,
  "job_id": "BC809208-4C1E-44DC-AF98-48E71B374440",
  "job_name": "Distribution clean up: distribution",
  "profile_id": "1",
  "profile_name": "Default agent profile",
  "run_status": "1"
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
