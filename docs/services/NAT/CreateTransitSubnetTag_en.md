# CreateTransitSubnetTag

- This API is used to add a tag to a specified transit subnet.
- A transit subnet can have up to 20 tags.
- This API is idempotent.
- If a tag to be added has the same key as an existing tag, the tag will be added and overwrite the existing one.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/transit-subnets/{{resource_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the transit subnet ID.
  --tag.key
    required    string    body    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --tag.value
    required    string    body    Specifies the request ID.
```

## Examples

```bash
hcloud NAT CreateTransitSubnetTag --cli-profile=profileName --project_id=value --resource_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
