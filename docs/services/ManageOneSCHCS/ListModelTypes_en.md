# ListModelTypes

Query model types that meet the query criteria.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/workorder/v3.0/model-types`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --app_id
    optional    string    query    Application ID.
  --id
    optional    string    query    Type ID.
  --limit
    optional    integer    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --name
    optional    string    query    Name.
  --start
    optional    integer    query    Indicates the start value for a pagination query. The value ranges from 0 to 999999999.The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListModelTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListModelTypes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListModelTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "list": [],
  "total": 10
}
```

## Common Error Codes

No built-in error code data for this service.
