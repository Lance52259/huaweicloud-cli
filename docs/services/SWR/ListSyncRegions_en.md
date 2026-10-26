# ListSyncRegions

Obtain the list of regions where image synchronization is available. You can manually synchronize images or configure automatic image synchronization to the regions returned by this API.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/regions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud SWR ListSyncRegions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].regionID
    string    Region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "regionID": "cn-north-4"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
