# ChangeApiVersionV2

This API is used to switch the version of an API. A version is generated based on the current definition of an API when the API is published. The version records the definition and status of the API when it is published.

You can switch between multiple versions of an API, but only one version of an API takes effect in the same environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/publish/{{api_id}}`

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
  --version_id
    optional    string    body    API version ID.
```

## Examples

```bash
hcloud APIG ChangeApiVersionV2/v2 --cli-profile=profileName --project_id=value --api_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "api_id": "5f918d104dc84480a75166ba99efff21",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "publish_id": "9191cdb430724d4b8586ed7f1b962ca2",
  "publish_time": "2020-08-03T03:27:49.483295655Z",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2000",
  "error_msg": "Parameter error: Serialization error: unexpected end of JSON input"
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
  "error_code": "APIG.3022",
  "error_msg": "The API version does not exist,id:ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
