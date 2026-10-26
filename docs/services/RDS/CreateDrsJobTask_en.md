# CreateDrsJobTask

Creating a DRS Synchronization Task

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/drs-job/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID, source instance.
  --database_list.[N]
    required    array<string>    body    database name
  --drs_node_type
    required    string    body    Drs instance specifications
  --source_user_name
    required    string    body    Source instance user account.
  --source_user_password
    required    string    body    Source instance user password.
  --target_instance_id
    required    string    body    Destination instance ID.
  --target_user_name
    required    string    body    Target instance user account.
  --target_user_password
    required    string    body    Password of the target instance user.
  --enterprise_project_id
    optional    string    body    Enterprise Project ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateDrsJobTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateDrsJobTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_list": [
      {}
    ],
    "drs_node_type": "value",
    "enterprise_project_id": "value",
    "source_user_name": "value",
    "source_user_password": "value",
    "target_instance_id": "value",
    "target_user_name": "value",
    "target_user_password": "value"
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
hcloud RDS CreateDrsJobTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Parameter description:
    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
