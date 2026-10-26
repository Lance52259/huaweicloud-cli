# ShowProxyConfigurations

This API is used to query kernel parameters of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --proxy_id
    required    string    path    Proxy instance ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --name
    optional    string    query    Parameter name. If this parameter is left empty, all parameters are queried.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowProxyConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowProxyConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowProxyConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total data records.
  configurations.[N].name
    string    Parameter name.
  configurations.[N].data_type
    string    Data type of the parameter.
  configurations.[N].elem_type
    string    Parent tag type of the parameter.
  configurations.[N].value_range
    string    Value range.
  configurations.[N].value
    string    Default parameter value.
  configurations.[N].description
    string    Parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "data_type": "integer",
      "description": "Specifies the execution duration threshold (in milliseconds) of SQL statements. If this threshold is exceeded, the statements will be recorded in proxy slow query logs. Default value: **500**",
      "elem_type": "system",
      "name": "slowLogQueryTime",
      "value": 500,
      "value_range": "200-50000"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
