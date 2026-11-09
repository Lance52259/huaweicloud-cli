# AssociateSignatureKeyV2

A signature key takes effect only after being bound to an API.

 When requesting the backend service, ROMA Connect APIC uses the signature key to cryptographically sign requests. The backend service verifies the signature to identify request sources.


 This API is used to bind a signature key to one or more published APIs. You can bind different signature keys to an API in different environments, but can bind only one signature key to the API in each environment.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/sign-bindings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --publish_ids.[N]
    required    array<string>    body    ID of an API publication record.
  --sign_id
    required    string    body    Signature key ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA AssociateSignatureKeyV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA AssociateSignatureKeyV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publish_ids": [
      {}
    ],
    "sign_id": "3a793b65a9034bdfae08924f149bfb4a"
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
hcloud ROMA AssociateSignatureKeyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  bindings.[N]
    array<string>    List of binding relationships between APIs and signature keys.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "bindings": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "api_name": "Api_http",
      "api_remark": "Web backend Api",
      "api_type": 1,
      "binding_time": "2020-08-03T04:00:11.638167852Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "api_group_001",
      "id": "25082bd52f74442bb1d273993d567938",
      "publish_id": "66a645f1d6294fa6899cb1ed1c51bc4c",
      "sign_id": "0b0e8f456b8742218af75f945307173c",
      "sign_key": "a071a20d460a4f639a636c3d7e3d8163",
      "sign_name": "signature_demo",
      "sign_secret": "dc02fc5f30714d6bb21888389419e2b3"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:sign_id. Please refer to the support documentation"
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
  "error_code": "APIG.3017",
  "error_msg": "Signature key 0b0e8f456b8742218af75f945307173c does not exist"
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
