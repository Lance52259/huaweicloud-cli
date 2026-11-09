# ShowApplicableInstances

This API is used to query instances that a parameter template can be applied to.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/applicable-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Definition**
    Parameter template ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Instance ID. Fuzzy search is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_name
    optional    string    query    **Definition**
    Instance name. Fuzzy search is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    **Definition**
    Index offset.
    The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    N/A
    **Range**
    The value must be a non-negative number.
    **Default Value**
    The default value is 0, indicating that the query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowApplicableInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowApplicableInstances --skeleton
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
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowApplicableInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    Maximum number of instances that the parameter can be applied to
    **Range**
    N/A
  instances.[N].id
    string    **Definition**
    Instance ID
    **Range**
    N/A
  instances.[N].name
    string    **Definition**
    Instance name
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1000,
  "instances": [
    {
      "id": "f38e203908bd4fae82714e88f12600f6in06",
      "name": "nosql-002A-shishuhao-0831"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
