# UpdateDeploymentGroup

This interface is used to modify host cluster information based on the host cluster ID. This interface will no longer be maintained after September 30, 2024.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v2/host-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    List of host cluster IDs.
  --name
    required    string    body    Host Cluster Name
  --auto_connection_test_switch
    optional    integer    body    The automatic test function has been removed. This field is invalid.
  --description
    optional    string    body    Description
  --slave_cluster_id
    optional    string    body    Specifies the ID of the customized slave resource pool.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_connection_test_switch": "0",
    "description": "This is a description",
    "name": "test",
    "slave_cluster_id": "9fee11a3722749598cd8468311e082d9"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --cli-profile=profileName --cli-jsonInput=request.json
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
