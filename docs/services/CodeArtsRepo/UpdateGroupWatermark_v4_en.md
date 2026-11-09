# UpdateGroupWatermark

This API is used to update the watermark settings of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/watermark`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --watermark
    required    boolean    body    **Definition**
    Watermark status.
    - - true: enabled.
    - false: disabled.
```

## Examples

```bash
hcloud CodeArtsRepo UpdateGroupWatermark/v4 --cli-profile=profileName --group_id=1 --watermark=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  watermark
    boolean    **Definition**
    Watermark status.
    - - true: enabled.
    - false: disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "watermark": false
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
