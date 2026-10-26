# ListNotSetChargeModeInstance

Get list of instances without payment set

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/clouddba/get-not-set-charge-mode-instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    optional    string    query    Database engine type
  --instance_id
    optional    string    query    Instance ID
```

## Examples

```bash
hcloud DAS ListNotSetChargeModeInstance --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_list.[N].instance_id
    string    Instance ID, unique identifier of the instance
  instance_list.[N].instance_name
    string    Instance name
  instance_list.[N].engine_type
    string    Database engine type
  quota_status
    integer    Quota Status
  quota_num
    integer    Open quota total count
  used_num
    integer    Used quota count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
