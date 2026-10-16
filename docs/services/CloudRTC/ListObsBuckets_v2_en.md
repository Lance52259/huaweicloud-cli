# ListObsBuckets

Querying the OBS Bucket List

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/rtc-ops/buckets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CloudRTC ListObsBuckets/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of buckets.
  buckets.[N].bucket
    string    OBS bucket name.
  buckets.[N].location
    string    Region where the OBS bucket resides.
  buckets.[N].creation_date
    string    Creation time, for example, 2020/07/16 15:11:55 GMT+08:00.
  buckets.[N].is_authorized
    boolean    Authentication.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
