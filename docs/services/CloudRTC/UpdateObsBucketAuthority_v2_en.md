# UpdateObsBucketAuthority

Authorizing and Canceling OBS Bucket Authorization

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `PUT /v2/rtc-ops/buckets/authentication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
