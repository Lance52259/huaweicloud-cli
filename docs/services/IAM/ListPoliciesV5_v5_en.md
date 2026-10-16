# ListPoliciesV5

This API is used to query all identity policies, including system-defined identity policies and custom identity policies.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language of the returned message. The value can be **zh-cn** or **en-us** and is **zh-cn** by default.
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
  --only_attached
    optional    boolean    query    Indicates whether to only list the identity policies with entities attached.
  --path_prefix
    optional    string    query    Resource path prefix, which consists of multiple character strings. Each character string must end with a slash (/) and can only contain letters, digits, and the following special characters: .,+@=_-, for example, **foo/bar/**.
  --policy_type
    optional    string    query    Identity policy type. The value can be custom or system-defined.
```

## Examples

1. Run `hcloud IAM ListPoliciesV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListPoliciesV5/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "only_attached": true,
    "path_prefix": "value",
    "policy_type": "value"
  }
}
```

```bash
hcloud IAM ListPoliciesV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
  },
  "policies": [
    {
      "attachment_count": 0,
      "created_at": "2023-09-25T07:49:11.582Z",
      "default_version_id": "v1",
      "description": "description",
      "path": "",
      "policy_id": "string",
      "policy_name": "name",
      "policy_type": "custom",
      "updated_at": "2023-09-25T07:49:11.582Z",
      "urn": "iam::accountid:policy:name"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
