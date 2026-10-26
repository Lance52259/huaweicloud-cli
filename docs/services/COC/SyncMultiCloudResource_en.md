# SyncMultiCloudResource

Manually synchronize user resources from cloud providers.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/multicloud-resources/sync`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vendor
    required    string    body    yunguang commercial information
  --account_id
    optional    string    body    account id of the vendor
```

## Examples

```bash
hcloud COC SyncMultiCloudResource --cli-profile=profileName --vendor=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    task id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "d8503bdd-8482-4e69-812e-68600bcc1142"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
