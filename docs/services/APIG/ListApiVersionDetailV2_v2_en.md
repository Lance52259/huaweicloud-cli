# ListApiVersionDetailV2

This API is used to query the details of a specified API version.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/versions/{{version_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --version_id
    required    string    path    API version.
```

## Examples

```bash
hcloud APIG ListApiVersionDetailV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "arrange_necessary": 2,
  "auth_opt": [
    {
      "app_code_auth_type": "DISABLE"
    }
  ],
  "auth_type": "AUTHORIZER",
  "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
  "backend_api": {
    "id": "1ce8fda3586d4371bd83c955df37e102",
    "register_time": "2020-07-31T12:42:51Z",
    "req_method": "GET",
    "req_protocol": "HTTPS",
    "req_uri": "/test/benchmark",
    "retry_count": "-1",
    "status": 1,
    "timeout": 5000,
    "update_time": "2020-08-02T16:32:47.077029Z",
    "url_domain": "56a7d7358e1b42459c9d730d65b14e59",
    "vpc_channel_info": {
      "cascade_flag": false,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "vpc_channel_port": 0,
      "vpc_channel_proxy_host": "www.example.com"
    },
    "vpc_channel_status": 1
  },
  "backend_params": [
    {
      "id": "8cb2eba19e7a4423a4e835647a8b8d76",
      "location": "HEADER",
      "name": "X-CONSTANT-HEADER",
      "origin": "CONSTANT",
      "remark": "constant_demo",
      "value": "demo"
    },
    {
      "id": "216ddda836e74d528f364ff589d9dd21",
      "location": "HEADER",
      "name": "app-id",
      "origin": "SYSTEM",
      "remark": "App ID of the API caller",
      "value": "$context.appId"
    }
  ],
  "backend_type": "HTTP",
  "cors": false,
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "group_name": "api_group_001",
  "id": "5f918d104dc84480a75166ba99efff21",
  "match_mode": "NORMAL",
  "name": "Api_http",
  "publish_time": "2020-08-03T01:36:00Z",
  "register_time": "2020-07-31T12:42:51Z",
  "remark": "Web backend API",
  "req_method": "GET",
  "req_protocol": "HTTPS",
  "req_uri": "/test/http",
  "result_failure_sample": "Example failure response",
  "result_normal_sample": "Example success response",
  "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "run_env_name": "RELEASE",
  "sampling_param": "10",
  "sampling_strategy": "RATE",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "trace_enabled": true,
  "type": 1,
  "update_time": "2020-08-02T16:32:47.046289Z",
  "version": "V0.0.1",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
