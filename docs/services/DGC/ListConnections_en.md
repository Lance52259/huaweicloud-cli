# ListConnections

Query connection list

- Service: DGC (DGC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --connectionName
    optional    string    query    Connection name.
  --limit
    optional    integer    query    Paging parameters, limited quantity per page, ranging from 1 to 100
  --offset
    optional    integer    query    Paging parameters, page count
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DGC ListConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DGC ListConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connectionName": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DGC ListConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  connections.[N].name
    string    -
  connections.[N].type
    string    -
  connections.[N].config
    object    -
  connections.[N].description
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
