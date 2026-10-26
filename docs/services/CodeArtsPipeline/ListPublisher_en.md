# ListPublisher

Query publisher list

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/{{domain_id}}/publisher/query-all`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --limit
    required    string    query    Limit
  --offset
    required    string    query    Offset
  --name
    optional    string    query    Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPublisher --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPublisher --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "auth_status": "processing",
      "description": "",
      "en_name": "aaa",
      "is_delete": 0,
      "last_update_time": "2023-11-07T18:54:02.411",
      "last_update_user_id": "847a5317086c41798469d0868535943a",
      "last_update_user_name": "devcloud_devcloud_h00485561_01",
      "logo_url": "",
      "name": "aaa",
      "publisher_unique_id": "7f1c6b0f12f94b3d9e37eee0b541d3ac",
      "source_url": "",
      "support_url": "aaa@aa.com",
      "tenant_id": "ce8df55870164338a72d7e828a966a2a",
      "user_id": "847a5317086c41798469d0868535943a",
      "website": ""
    },
    {
      "auth_status": "processing",
      "description": "",
      "en_name": "dfdg",
      "is_delete": 0,
      "last_update_time": "2023-10-31T14:18:06.356",
      "last_update_user_id": "d61bdd3214a441b6ad630ce8a9c1015a",
      "last_update_user_name": "devcloud_devcloud_h00485561_01/SysReservedV3_pipel",
      "logo_url": "",
      "name": "fdfg",
      "publisher_unique_id": "4ea3d6eb6f9d40e681d7b555161dffc2",
      "source_url": "",
      "support_url": "fgddf",
      "tenant_id": "ce8df55870164338a72d7e828a966a2a",
      "user_id": "d61bdd3214a441b6ad630ce8a9c1015a",
      "website": ""
    },
    {
      "auth_status": "accept",
      "description": "aa",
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
  ],
  "limit": 10,
  "offset": 0,
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
