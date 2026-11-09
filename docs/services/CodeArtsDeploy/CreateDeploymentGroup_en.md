# CreateDeploymentGroup

Create a host cluster in the project. This interface will no longer be maintained after September 30, 2024. You are advised to use the CreateHostCluster interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v2/host-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Host Cluster Name
  --os
    required    string    body    Operation system: windows|linux
  --project_id
    required    string    body    Project ID
  --region_name
    required    string    body    Specifies the site information.
  --description
    optional    string    body    Description
  --is_proxy_mode
    optional    integer    body    Indicates whether the host-cluster is proxy mode, 1:true; 0:false
  --slave_cluster_id
    optional    string    body    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the slave cluster is customized, the slave cluster ID is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy CreateDeploymentGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateDeploymentGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "is_proxy_mode": 1,
    "name": "string",
    "os": "windows",
    "project_id": "string",
    "region_name": "string",
    "slave_cluster_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy CreateDeploymentGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    List of host cluster IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "f3938bd63e354d2bb9d9cf7b5dc3bf95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
