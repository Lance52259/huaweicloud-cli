# ListAiApplications

List AI applications, including application status and associated PG instance info. This API is usually called first to locate the target before deleting an application. Supports filtering Supabase applications by type.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ai-application/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    -
  --enable_ssl
    optional    boolean    query    Filter by whether SSL is enabled.
  --end_created_time
    optional    string    query    -
  --id
    optional    string    query    Filter by application ID.
  --limit
    optional    integer    query    -
  --managed_instance_id
    optional    string    query    Filter by associated PG instance ID.
  --managed_instance_name
    optional    string    query    Filter by associated PG instance name.
  --mode
    optional    string    query    Filter by deployment mode.
  --name
    optional    string    query    Filter by application name.
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    -
  --sort_key
    optional    string    query    -
  --start_created_time
    optional    string    query    -
  --status
    optional    string    query    Filter by status.
  --type
    optional    string    query    Filter by application type. Pass supabase for Supabase applications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListAiApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListAiApplications --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enable_ssl": true,
    "end_created_time": "value",
    "id": "value",
    "limit": 1,
    "managed_instance_id": "value",
    "managed_instance_name": "value",
    "mode": "value",
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_created_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListAiApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    array    -
  data.id
    string    -
  data.managed_instance_id
    string    Associated PG instance ID.
  data.name
    string    -
  data.status
    string    -
  total_count
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "id": "string",
      "managed_instance_id": "string",
      "name": "string",
      "status": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
