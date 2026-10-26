# ListEnterpriseProjectCollect

Query Enterprise Project Collection.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/enterprise-project-collect`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    The number of entries displayed per page in pagination query.
  --id
    optional    string    query    Unique ID.
  --marker
    optional    string    query    Pagination parameter, the last ID of the previous page request.
```

## Examples

```bash
hcloud COC ListEnterpriseProjectCollect --cli-profile=profileName --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    unique id
  data.[N].user_id
    string    user id
  data.[N].ep_id_list.[N]
    array<string>    enterprise Project Collection List
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "ep_id_list": [
        "0",
        "a30b64a9-4b25-46b1-b063-ed477ee94069",
        "fae3f65d-43b1-4ec6-bd0f-ba23c3d1df05"
      ],
      "id": "67f377fb82f8e23d90f75574",
      "user_id": "653989085ba7487184d7cf219b8aa51e"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
