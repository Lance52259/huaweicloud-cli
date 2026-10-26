# ListAppTypes

Query the application types list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/types`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 50.
  --name
    optional    string    query    Indicates the application department.
  --start
    optional    integer    query    Start page of the pagination query.
  --type_id
    optional    string    query    Indicates the type id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAppTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAppTypes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "type_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAppTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_total": 2,
  "total": 2,
  "types": [
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345asdfg",
      "name": "big data1"
    },
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345tgtgtgtgt",
      "name": "big data2"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
