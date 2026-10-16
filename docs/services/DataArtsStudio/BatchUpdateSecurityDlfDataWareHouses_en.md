# BatchUpdateSecurityDlfDataWareHouses

This API is used to update the fine-grained authentication status of DataArts Factory data connections.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/fgac/dlf/datawarehouses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --fgac_ids.[N].dw_id
    optional    string    body    Data connection ID. For details about how to obtain it, see [Querying DataArts Factory Data Connections That Support Fine-grained Authentication](ListSecurityDlfDataWareHouses.xml).
  --fgac_ids.[N].fgac_flag
    optional    boolean    body    Whether to enable fine-grained authentication. Value **true** means to enable it, and **false** means to disable it.
  --fgac_ids.[N].fgac_type
    optional    string    body    Fine-grained authentication type. This parameter is valid only if fine-grained authentication is enabled. Value **0** indicates fine-grained authentication for the development mode, which supports script execution and job test in DataArts Factory. Value **1** indicates fine-grained authentication for the scheduling mode, which supports script execution, job test, and job execution in DataArts Factory.
```

## Examples

1. Run `hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "fgac_ids": [
      {
        "dw_id": "value",
        "fgac_flag": true,
        "fgac_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Data connection ID
  results.[N].status
    boolean    Whether the update is successful. Value **true** indicates that the update is successful, and **false** indicates that the update fails.
  results.[N].error_msg
    string    Error message of the fine-grained authentication status update
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_msg": "",
      "id": "7c8a2d85d917492bb3195377cd9c36be",
      "status": true
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
