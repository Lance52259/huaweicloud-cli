# UpdatePhoneName

This API is used to modify the cloud phone name based on the cloud phone ID.

- Service: CPH (CPH)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cloud-phone/phones/{{phone_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --phone_id
    required    string    path    Specifies the cloud phone ID.
  --phone_name
    required    string    body    Specifies the cloud phone name. The name can contain a maximum of 60 characters, including letters, digits, hyphens (-), and underscores (_).
```

## Examples

```bash
hcloud CPH UpdatePhoneName --cli-profile=profileName --project_id=value --phone_id=value --phone_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "135d898e69344a13925a0899e1a4ac53"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
