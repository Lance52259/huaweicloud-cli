# BatchPublishOrOfflineApiV2

This API is used to publish multiple APIs in an environment or to remove multiple APIs from the environment in which they have been published.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/publish`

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
    required    string    query    - online: publish APIs
    - offline: take APIs offline
  --env_id
    required    string    body    Environment ID.
  --apis.[N]
    optional    array<string>    body    IDs of APIs to be published or taken offline. A maximum of 1000 APIs are allowed at a time. Either apis or group_id must be specified.
  --group_id
    optional    string    body    API group ID. Either apis or group_id must be specified.
  --remark
    optional    string    body    Description of the publication.
    
    It cannot exceed 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG BatchPublishOrOfflineApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG BatchPublishOrOfflineApiV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apis": [
      {}
    ],
    "env_id": "string",
    "group_id": "string",
    "remark": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG BatchPublishOrOfflineApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure.[N].api_id
    string    ID of an API that fails to be published or taken offline.
  failure.[N].api_name
    string    Name of an API that fails to be published or taken offline.
  failure.[N].error_code
    string    Error code.
  failure.[N].error_msg
    string    Error message.
  success.[N].api_id
    string    API ID.
  success.[N].api_name
    string    API name.
  success.[N].env_id
    string    ID of the environment in which the API has been published.
  success.[N].publish_id
    string    Publication record ID.
  success.[N].publish_time
    string    Publication time.
  success.[N].remark
    string    Description about the publication.
  success.[N].version_id
    string    API version currently in use.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "api_id": "abd9c4b2ff974888b0ba79be7e6b2762",
      "error_code": "APIG.3002",
      "error_msg": "Api abd9c4b2ff974888b0ba79be7e6b2762 not found"
    }
  ],
  "success": [
    {
      "api_id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "api_name": "Api_mock",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "publish_id": "9f27d1dc4f4242a9abf88e563dbfc33d",
      "publish_time": "2020-08-03T03:01:31.26522821Z",
      "remark": "Published to the production environment",
      "version_id": "632b2c9e022941969af9a1d45735ae2c"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \\\"online\\\" or \\\"offline\\\""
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
