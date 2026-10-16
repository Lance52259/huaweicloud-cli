# ListActions

This API is used to query operation records.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listactions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    string    query    Number of displayed items on each page, the default value is 10.
  --offset
    optional    string    query    The start value of the query, default value is 0.
```

## Examples

```bash
hcloud CSS ListActions/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  actions.[N].id
    string    Operation record ID.
  actions.[N].actionType
    string    Operation type.
  actions.[N].confContent
    string    Configuration file content.
  actions.[N].status
    string    Operation status.
  actions.[N].updateAt
    string    Update time. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
  actions.[N].errorMsg
    string    Error information. If the operation status is **success**, the value of this parameter is **null**.
  actions.[N].message
    string    Content.
  totalSize
    integer    Total number of operation records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "actionType": "stop",
      "confContent": "xxxxxxxx",
      "errorMsg": "xxxxxxxx",
      "id": "e487cb83-1b30-435d-a11a-def463bbe9aa",
      "message": {
        "confNames": "conf1",
        "keepAlive": "0"
      },
      "status": "success",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
