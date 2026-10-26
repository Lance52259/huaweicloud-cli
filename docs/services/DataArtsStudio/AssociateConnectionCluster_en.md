# AssociateConnectionCluster

This API is used to bind a cluster to a created resource group network connection.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration/connections/{{connection_id}}/associate-cluster`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --connection_id
    required    string    path    Connection ID, which is used to identify the UUID of the resource group network connection.
  --clusters.[N]
    required    array<string>    body    List of cluster names to be bound to the resource group network connection. The maximum length of a single item is 128 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio AssociateConnectionCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio AssociateConnectionCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clusters": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio AssociateConnectionCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed successfully. The value **true** indicates that the request is executed successfully.
  message
    string    System prompt. This parameter may be empty when the request is executed successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMR.00002",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
