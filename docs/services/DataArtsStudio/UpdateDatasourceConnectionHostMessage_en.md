# UpdateDatasourceConnectionHostMessage

This API is used to modify data source host information in a DLI resource group network connection. Only full replacement is supported.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/migration/instances/{{instance_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --hosts.[N].ip
    required    string    body    IPv4 address of the host.
  --hosts.[N].name
    required    string    body    Custom host name. The length is 128 characters. It consists of digits, letters, underscores (_), hyphens (-), and periods (.), and must start with a letter.
```

## Examples

1. Run `hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "hosts": [
      {
        "ip": "value",
        "name": "value"
      }
    ]
  },
  "path": {
    "connection_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateDatasourceConnectionHostMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
