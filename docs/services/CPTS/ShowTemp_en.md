# ShowTemp

This API is used to query a transaction.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    path    Transaction ID.
```

## Examples

```bash
hcloud CPTS ShowTemp --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "temp_info": {
    "contents": [
      {
        "conditions": null,
        "content": [
          {
            "content": {
              "body_type": 0,
              "bodys": [],
              "check_end_length": null,
              "check_end_str": null,
              "check_end_type": null,
              "connect_timeout": 5000,
              "connect_type": 1,
              "headers": [
                {
                  "key": "Content-Type",
                  "value": "application/json"
                }
              ],
              "http_version": "HTTP/1.1",
              "method": "GET",
              "name": "Msg-73387",
              "protocol_type": 2,
              "return_timeout": 5000,
              "return_timeout_param": null,
              "url": "https://www.huaweicloud.com"
            },
            "content_type": 2
          }
        ],
        "content_id": 21531,
        "data": null,
        "data_type": 0,
        "index": -1,
        "is_continue": false,
        "is_disabled": false,
        "selected_temp_name": ""
      }
    ],
    "description": "",
    "enable_pre": false,
    "for_loop_params": [],
    "id": 21531,
    "logic_controller": {
      "condition": null,
      "for_loop_params": null
    },
    "name": "transaction",
    "project_id": 17543,
    "temp_type": 0,
    "variables": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
