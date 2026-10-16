# ShowPublisher

Show Publisher Detail

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/publisher/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --[N]
    required    array<string>    body    -
```

## Examples

1. Run `hcloud CodeArtsPipeline ShowPublisher --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ShowPublisher --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ShowPublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "b9fc8fb6d9194536ac66dd74c2212126": {
    "auth_status": "accept",
    "description": 11,
    "en_name": "kejiyouxiangongsi",
    "is_delete": 0,
    "last_update_time": "2023-02-21T09:22:34.528",
    "last_update_user_id": "847a5317086c41798469d0868535943a",
    "last_update_user_name": "devcloud_devcloud_h00485561_01",
    "logo_url": "/api/v1/ce8df55870164338a72d7e828a966a2a/common/get-plugin-icon?object_key =default-cfb6036d13404631a04a5e7f3a5899b2-kubernetes.png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=publish",
    "name": "XXX",
    "publisher_unique_id": "b9fc8fb6d9194536ac66dd74c2212126",
    "source_url": "",
    "support_url": "5555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555",
    "tenant_id": "ce8df55870164338a72d7e828a966a2a",
    "user_id": "847a5317086c41798469d0868535943a",
    "website": "https://tinydesign.cloudbu.huawei.com/rp/team/ptnixbayoz"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
