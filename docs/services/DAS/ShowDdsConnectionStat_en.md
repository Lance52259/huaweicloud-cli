# ShowDdsConnectionStat

Show dds connection stat

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dds-connection-stat`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --cur_page
    optional    integer    query    -
  --node_id
    optional    string    query    -
  --per_page
    optional    integer    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowDdsConnectionStat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDdsConnectionStat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "node_id": "value",
    "per_page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowDdsConnectionStat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_connections
    integer    Total connection count
  total_inner_connections
    integer    Internal connection total count
  total_outer_connections
    integer    External connection total count
  inner_connections.[N].client_ip
    string    Client IP
  inner_connections.[N].count
    integer    Connection count
  outer_connections.[N].client_ip
    string    Client IP
  outer_connections.[N].count
    integer    Connection count
  inner_connections_size
    integer    Internal connection details total count
  outer_connections_size
    integer    External connection details total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
