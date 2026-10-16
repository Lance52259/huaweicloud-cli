# ShowDetailsOfCustomAuthorizersV2

This API is used to query the details of a custom authorizer.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/authorizers/{{authorizer_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --authorizer_id
    required    string    path    Custom authorizer ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG ShowDetailsOfCustomAuthorizersV2/v2 --cli-profile=profileName --project_id=value --authorizer_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorizer_alias_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814:!v1",
  "authorizer_type": "FUNC",
  "authorizer_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814",
  "authorizer_version": "v1",
  "create_time": "2020-07-31T11:55:43Z",
  "id": "0d982c1ac3da493dae47627b6439fc5c",
  "identities": [
    {
      "location": "HEADER",
      "name": "header"
    }
  ],
  "name": "Authorizer_demo",
  "network_type": "V1",
  "ttl": 0,
  "type": "FRONTEND",
  "user_data": "authorizer_test"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:type. Please refer to the support documentation"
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
  "error_code": "APIG.3081",
  "error_msg": "authorizer with id: 0d982c1ac3da493dae47627b6439fc5c not found"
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
