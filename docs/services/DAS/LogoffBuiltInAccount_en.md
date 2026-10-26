# LogoffBuiltInAccount

built in account logoff

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/logoff-built-in-account`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    request language. en-us:english. zh-cn:chinese
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    datastore type. only mysql supported
```

## Examples

```bash
hcloud DAS LogoffBuiltInAccount --cli-profile=profileName --project_id=value --instance_id=value --datastore_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
""
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
