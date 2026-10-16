# RemoveIpGroupIp

This API is used to remove CIDR blocks from an IP address group.
This is an asynchronous API. The removal is not complete even after a response is returned. You can call the API for querying the IP address group details to check whether the removal is complete. If the IP address group status is **ACTIVE**, the CIDR blocks are removed.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/ip-groups/{{ip_group_id}}/remove-ips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --ip_list.[N]
    required    array<string>    body    Specifies the CIDR blocks in the IP address group. A maximum of 20 CIDR blocks can be deleted at a time.
```

## Examples

1. Run `hcloud GA RemoveIpGroupIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA RemoveIpGroupIp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ip_list": [
      {}
    ]
  },
  "path": {
    "ip_group_id": "value"
  }
}
```

```bash
hcloud GA RemoveIpGroupIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
