# UpdateObsBucketAuthority

Authorizing and Canceling OBS Bucket Authorization

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `PUT /v2/rtc-ops/buckets/authentication`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --bucket
    required    string    body    OBS bucket name.
  --location
    required    string    body    Region where a bucket resides.
  --operation
    required    integer    body    Operation. The options are as follows: 1: authorize; 0: cancel authorization.
  --project_id
    optional    string    body    HUAWEI CLOUD project ID of the tenant.
```

## Examples

```bash
hcloud CloudRTC UpdateObsBucketAuthority/v2 --cli-profile=profileName --bucket=value --location=value --operation=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
