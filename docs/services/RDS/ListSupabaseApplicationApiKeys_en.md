# ListSupabaseApplicationApiKeys

Paginated query of ApiKey metadata. The list does not contain plaintext.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase/api-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
  --end_created_time
    optional    string    query    -
  --id
    optional    string    query    -
  --limit
    optional    integer    query    -
  --name
    optional    string    query    -
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    -
  --sort_key
    optional    string    query    -
  --start_created_time
    optional    string    query    -
  --status
    optional    string    query    -
  --type
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSupabaseApplicationApiKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSupabaseApplicationApiKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_created_time": "value",
    "id": "value",
    "limit": 1,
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
hcloud RDS ListSupabaseApplicationApiKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    array    -
  data.created_time
    integer    -
  data.created_user
    string    -
  data.id
    string    -
  data.name
    string    -
  data.remark
    string    -
  data.status
    string    -
  data.type
    string    -
  data.updated_time
    integer    -
  data.updated_user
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
      "created_time": 0,
      "created_user": "string",
      "id": "string",
      "name": "string",
      "remark": "string",
      "status": "normal",
      "type": "publishable",
      "updated_time": 0,
      "updated_user": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
