# ListTags

Query O&M plane tags.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
