# ListInstancesConfigurations

Query the instance list of application parameter templates

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/query-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --config_id
    required    string    path    Configuration ID
  --limit
    optional    integer    query    Query record count. Default is 10, cannot be negative, minimum value is 1, maximum value is 100.
  --offset
    optional    integer    query    Index position, offset. Start querying from the data offset by offset entries after the first data entry. The default is 0 (offset 0 entries, indicating querying starts from the first data entry). It must be a number and cannot be negative.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInstancesConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInstancesConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "entity_id": "70308e5ca5dd4555be02a596ecd3e5acin01",
      "entity_name": "lixu"
    }
  ],
  "instance_count_limit": 1000,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
