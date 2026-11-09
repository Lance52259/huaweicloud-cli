# ModifySupabaseApplicationStorage

When enabled=false, bucket_name/ak/sk must all be empty; when enabled=true, all are required.
show does not return sk, so omitting sk in partial update retains it.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/storage`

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
  --enabled
    required    boolean    body    -
  --ak
    optional    string    body    -
  --bucket_name
    optional    string    body    -
  --sk
    optional    string    body    show does not return; omitting in partial update retains it.
  --type
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ModifySupabaseApplicationStorage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifySupabaseApplicationStorage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ak": "value",
    "bucket_name": "value",
    "enabled": true,
    "sk": "value",
    "type": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ModifySupabaseApplicationStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
