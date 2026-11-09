# ListApiVersionsV2

This API is used to query the historical versions of an API. APIG retains a maximum of 10 historical versions for each API in an environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/publish/{{api_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --env_id
    optional    string    query    Environment ID.
  --env_name
    optional    string    query    Environment name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApiVersionsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApiVersionsV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "env_id": "value",
    "env_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApiVersionsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  api_versions.[N].api_id
    string    API ID.
  api_versions.[N].env_id
    string    ID of the environment in which the API has been published.
  api_versions.[N].env_name
    string    Name of the environment in which the API has been published.
  api_versions.[N].publish_time
    string    Publication time.
  api_versions.[N].remark
    string    Description about the publication.
  api_versions.[N].status
    integer    Version status.
    - 1: effective
    - 2: not effective
  api_versions.[N].version_id
    string    API version ID.
  api_versions.[N].version_no
    string    API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_versions": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "publish_time": "2020-08-03T01:36:00Z",
      "status": 1,
      "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b",
      "version_no": "20200803093600"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:env_name. Please refer to the support documentation"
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
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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
