# DeleteAccessConfig

Deleting Log Access

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v3/{{project_id}}/lts/access-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_config_id_list.[N]
    required    array<string>    body    Log access ID list
```

## Examples

1. Run `hcloud LTS DeleteAccessConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS DeleteAccessConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_config_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS DeleteAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "access_config_detail": {
        "black_paths": [
          "/wjy/hei/tesxxx",
          "/wjy/hei/tesxxx"
        ],
        "format": {
          "single": {
            "mode": "wildcard",
            "value": "1111"
          }
        },
        "paths": [
          "/wjy/tesxxx",
          "/wjy/texxx",
          "/wjyxxxxx"
        ],
        "windows_log_info": {
          "categorys": [
            "System",
            "Application",
            "Security",
            "Setup"
          ],
          "event_level": [
            "information",
            "warning",
            "error",
            "critical",
            "verbose"
          ],
          "time_offset": {
            "offset": 168,
            "unit": "hour"
          }
        }
      },
      "access_config_id": "aa58d29e-21a9-4761-ba16-8xxxxx",
      "access_config_name": "Collecting Wjyxxxxxt2",
      "access_config_tag": [
        {
          "key": "xxx",
          "value": "xxx"
        },
        {
          "key": "xxx1",
          "value": "xxx1"
        }
      ],
      "access_config_type": "AGENT",
      "create_time": 1635043645628,
      "host_group_info": {
        "host_group_id_list": [
          "de4dbed4-a3bc-4877-a7ee-0xxxxxx6"
        ]
      },
      "log_info": {
        "log_group_id": "9a7e2183-2d6d-4732-9a9b-e89xxxxx0",
        "log_group_name": "lts-groupxxxxxka",
        "log_stream_id": "c4de0538-53e6-41fd-b951-a8xxxxx58d7",
        "log_stream_name": "lts-topic-txxxxx"
      }
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid access config id"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
