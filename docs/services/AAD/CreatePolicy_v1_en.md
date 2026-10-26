# CreatePolicy

Creating Policy

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/cnad/policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    policy name
  --package_id
    required    string    body    package id
  --description
    optional    string    body    description
```

## Examples

```bash
hcloud AAD CreatePolicy/v1 --cli-profile=profileName --name=value --package_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    policy id
  name
    string    policy name
  package_id
    string    package id
  description
    string    description
  clean_threshold
    integer    clean threshold
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clean_threshold": 100,
  "description": "description",
  "id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
  "name": "name",
  "package_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
