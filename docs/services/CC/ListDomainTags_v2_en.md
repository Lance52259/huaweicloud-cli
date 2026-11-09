# ListDomainTags

This API is used to query all the tags by resource type. This API is a historical API. You are advised to use the APIs described in "Querying the Tags Added to a Cloud Connection" and "Querying the Tags of a Bandwidth Package".

- Service: CC (CC)
- API Version: v2
- Request: `GET /v3/{{domain_id}}/ccaas/{{resource_type}}/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --resource_type
    required    string    path    Resource type.
    
    - **cloud-connection**: cloud connection
    - **bandwidth-package**: bandwidth package
```

## Examples

```bash
hcloud CC ListDomainTags/v2 --cli-profile=profileName --domain_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
  tags.[N].values.[N]
    array<string>    List of values with the same key.
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
