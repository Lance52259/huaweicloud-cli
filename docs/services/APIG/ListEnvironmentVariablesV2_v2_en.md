# ListEnvironmentVariablesV2

This API is used to query all environment variables under an API group.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/env-variables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --group_id
    required    string    query    API group ID.
  --env_id
    optional    string    query    Environment ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name (variable_name) for exact matching
  --variable_name
    optional    string    query    Variable name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListEnvironmentVariablesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListEnvironmentVariablesV2/v2 --skeleton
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
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "precise_search": "value",
    "variable_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListEnvironmentVariablesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  variables.[N]
    array<string>    Environment variable list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 2,
  "total": 2,
  "variables": [
    {
      "env_id": "cca3616af3684b329064b2a631cb3eeb",
      "group_id": "73c58022f20d495aa18885d718647f09",
      "id": "09ab8135722440b9bf5d107f2a09d409",
      "variable_name": "port",
      "variable_value": "8080"
    },
    {
      "env_id": "7a1ad0c350844ee69479b47df9a881cb",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "id": "25054838a624400bbf2267cf5b3a3f70",
      "variable_name": "address",
      "variable_value": "192.168.1.5"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
