# CreateOrDeletePublishRecordForApiV2

This API is used to publish an API or take an API offline.

An API can be called only in an environment where the API has been published. APIs that have not been published cannot be called.

You can remove an API from an environment in which it has been published. After this operation, the API can no longer be called in the environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --action
    required    string    body    Operation to perform.
    - online: publish APIs
    - offline: take APIs offline
  --api_id
    required    string    body    ID of the API to be published or taken offline.
  --env_id
    required    string    body    ID of the environment in which the API will be published.
  --remark
    optional    string    body    Description about the publishing. It cannot exceed 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "online",
    "api_id": "57e7248244ee457cb0ddb64b012f4cbe",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "remark": "Publish to the production environment"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  api_id
    string    API ID.
  api_name
    string    API name.
  env_id
    string    ID of the environment in which the API has been published.
  publish_id
    string    Publication record ID.
  publish_time
    string    Publication time.
  remark
    string    Description about the publication.
  version_id
    string    API version currently in use.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "api_id": "5f918d104dc84480a75166ba99efff21",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "publish_id": "9191cdb430724d4b8586ed7f1b962ca2",
  "publish_time": "2020-08-03T01:36:00.592970615Z",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:action. Please refer to the support documentation"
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
