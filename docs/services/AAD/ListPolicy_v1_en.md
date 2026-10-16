# ListPolicy

Querying Policy List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Limit. Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after the offset are queried.
  --policy_name
    optional    string    query    policy name
```

## Examples

```bash
hcloud AAD ListPolicy/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    The number of policies
  items.[N].id
    string    id
  items.[N].package_id
    string    package id
  items.[N].package_name
    string    package name
  items.[N].name
    string    policy name
  items.[N].description
    string    description
  items.[N].region
    string    region id
  items.[N].clean_threshold
    integer    clean threshold
  items.[N].num_protected_ip
    integer    the number of protected ips
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "clean_threshold": 120,
      "id": "798d8975-f7cf-490f-b990-747ebaf41248",
      "name": "sadf",
      "num_protected_ip": 0,
      "package_id": "09b5ae8e-ae05-49ff-80fc-8bdf68c16499",
      "package_name": "test",
      "region": "cn-north-4"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
