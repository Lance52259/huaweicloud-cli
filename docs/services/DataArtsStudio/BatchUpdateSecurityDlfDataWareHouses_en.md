# BatchUpdateSecurityDlfDataWareHouses

This API is used to update the fine-grained authentication status of DataArts Factory data connections.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/fgac/dlf/datawarehouses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fgac_ids": [
      {
        "dw_id": "string",
        "fgac_flag": true,
        "fgac_type": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
