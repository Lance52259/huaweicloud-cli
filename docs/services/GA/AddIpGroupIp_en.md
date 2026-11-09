# AddIpGroupIp

This API is used to add CIDR blocks to an IP address group.
This is an asynchronous API. CIDR blocks are not added even after a response is returned. You can call the API for querying the IP address group details to check whether CIDR blocks are added. If the IP address group status is **ACTIVE**, the CIDR blocks are added.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/ip-groups/{{ip_group_id}}/add-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --ip_list.[N].cidr
    required    string    body    Specifies the CIDR block in the IP address group.
  --ip_list.[N].description
    optional    string    body    Describes the CIDR block in the IP address group. The value can contain 0 to 255 characters and cannot contain <>.
```

## Examples

```bash
hcloud GA AddIpGroupIp --cli-profile=profileName --ip_group_id=value --ip_list.[N].cidr=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
