# ShowOpeningInfo

Get opening Information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/clouddba/get-opening-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    Instance ID
```

## Examples

```bash
hcloud DAS ShowOpeningInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  open
    boolean    is open
  is_quota_exceed
    boolean    is the quota been exceeded
  quota_num
    integer    Open quota total count
  used_num
    integer    Used quota count
  is_charge
    boolean    is charge
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
