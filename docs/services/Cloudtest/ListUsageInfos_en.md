# ListUsageInfos

Obtaining information about used resources in tenant orders

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/domain/usage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    query    Project UUID
```

## Examples

```bash
hcloud Cloudtest ListUsageInfos --cli-profile=profileName --project_uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].name
    string    Resource Name
  value.[N].id
    string    Resource ID
  value.[N].amount
    string    Total Resources
  value.[N].used
    string    Consumed Usage
  value.[N].used_percent
    integer    Indicates the percentage of used resource capacity. For example, the value of 80% is 80.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "value": [
    {
      "amount": "10",
      "id": "12345678911",
      "name": "testcase",
      "usage_info": [
        null
      ],
      "used": "0",
      "used_percent": 80
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
