# ListInstancesInfoDiagnosis

query the diagnosis result of a specified diagnosis item

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/diagnosis/info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --diagnosis
    required    string    query    diagnosis item
  --engine
    required    string    query    engine type
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInstancesInfoDiagnosis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstancesInfoDiagnosis --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "diagnosis": "value",
    "engine": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInstancesInfoDiagnosis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  diagnosis
    string    diagnosis item
  instances
    array    instance information
  instances.id
    string    instance id
  total_count
    integer    number of instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diagnosis": "high_pressure",
  "instances": [
    {
      "id": "string"
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
