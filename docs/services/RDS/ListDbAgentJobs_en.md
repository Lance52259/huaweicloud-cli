# ListDbAgentJobs

This API is used to query agent jobs of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-jobs`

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
  --job_type
    optional    string    query    Job type.
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListDbAgentJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListDbAgentJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListDbAgentJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "agent_type": "snapshot",
      "failure_count": 1,
      "is_enabled": true,
      "job_id": "BC809208-4C1E-44DC-AF98-48E71B374440",
      "job_name": "Distribution clean up: distribution",
      "last_failure_time": "2023-01-05T08:00:00+0000",
      "profile_id": "1",
      "profile_name": "Default agent profile",
      "publication_name": "pub_name",
      "run_status": "succeeded",
      "run_time": "2023-01-05T08:00:00+0000"
    }
  ],
  "total_count": 1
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
