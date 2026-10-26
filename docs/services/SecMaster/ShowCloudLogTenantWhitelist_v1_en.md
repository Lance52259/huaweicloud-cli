# ShowCloudLogTenantWhitelist

This API is used to query whether industry monitoring is enabled.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/tenant/whitelist`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --domain_id
    required    string    query    Account ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowCloudLogTenantWhitelist/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowCloudLogTenantWhitelist/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ShowCloudLogTenantWhitelist/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Tenant ID.
  dw_region
    string    Data warehouse region.
  enable
    boolean    Whether to enable.
  project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
