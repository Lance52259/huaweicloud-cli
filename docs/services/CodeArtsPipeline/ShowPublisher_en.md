# ShowPublisher

Show Publisher Detail

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/publisher/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --[N]
    required    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ShowPublisher --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ShowPublisher --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ShowPublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
