# CreateResourceConfig

This API is used to create cloud log resources.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/resource`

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
    required    string    body    Tenant ID.
  --resources.[N].enable
    required    string    body    Whether to enable. Options: **active** and **inactive**.
  --resources.[N].region_id
    required    string    body    Region ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateResourceConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateResourceConfig/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
    "resources": [
      {
        "enable": "active",
        "region_id": "cn-southwest-2"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateResourceConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datasets.[N].alert
    boolean    Whether to trigger an alert.
  datasets.[N].allow_alert
    boolean    Whether to configure an alert.
  datasets.[N].allow_lts
    boolean    Whether to allow long-term storage.
  datasets.[N].create_time
    integer    Creation time, which is a timestamp in milliseconds.
  datasets.[N].domain_id
    string    Tenant ID, which uniquely identifies a tenant.
  datasets.[N].enable
    string    Enabling status. For example, **active** indicates that the rule is enabled.
  datasets.[N].project_id
    string    Project ID, which is unique.
  datasets.[N].region
    boolean    Whether the data is region-level data.
  datasets.[N].region_id
    string    Region ID, which indicates the current region.
  datasets.[N].success
    boolean    Whether the operation is successful.
  datasets.[N].total
    integer    Total number of records.
  datasets.[N].update_time
    integer    Update time, which is a timestamp in milliseconds.
  datasets.[N].workspace_id
    string    Workspace ID, which uniquely identifies a workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
