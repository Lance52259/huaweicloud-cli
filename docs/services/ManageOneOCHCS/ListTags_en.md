# ListTags

Query O&M plane tags.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pageNo
    required    integer    query    Indicates the page no.
  --pageSize
    required    integer    query    Indicates the page size.
  --tagTypeId
    required    string    query    Indicates the tag type id.
  --name
    optional    string    query    Indicates the tag value.
  --source
    optional    string    query    Indicates the tag resource.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "name": "value",
    "pageNo": 1,
    "pageSize": 1,
    "source": "value",
    "tagTypeId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "columns": {
        "value1": "owner",
        "value2": "123",
        "value3": "example@example.com"
      },
      "id": "123",
      "key": "key1",
      "resourceDetail": "Switch:1;Rack Server:2;Storage:1;Virtual Private Cloud:2;Elastic Cloud Server:5;",
      "value": "value"
    }
  ],
  "errorMsg": null,
  "pageNo": 1,
  "pageSize": 20,
  "retCode": "00000000",
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
