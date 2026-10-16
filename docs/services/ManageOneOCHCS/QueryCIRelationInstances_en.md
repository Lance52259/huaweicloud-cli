# QueryCIRelationInstances

Query the data of instances in a specified CI relationship.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/relations/{{relation-name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --relation-name
    required    string    path    Indicates the name of the relationship.The value is selected from relationship types provided in  *Resources* *Northbound* *Model*.
  --pageNo
    optional    integer    query    Indicates the number of a page. For example, **1** indicates the first page.
  --pageSize
    optional    integer    query    Indicates the number of CI view classes on each page, which works together with **pageNo**.
```

## Examples

```bash
hcloud ManageOneOCHCS QueryCIRelationInstances --cli-profile=profileName --relation-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "id": 1,
      "ipAddress": "127.0.0.1",
      "key": "123",
      "last_Modified": 1,
      "portId": 5361208579524737000,
      "projectId": "123",
      "relation_Id": 1,
      "relation_Name": "1",
      "subnetId": 8331110280058421000
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## Common Error Codes

No built-in error code data for this service.
