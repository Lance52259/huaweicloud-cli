# ListEndpointIpaddresses

This API is used to query the IP addresses of an endpoint.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/endpoints/{{endpoint_id}}/ipaddresses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Endpoint ID
```

## Examples

```bash
hcloud DNS ListEndpointIpaddresses --cli-profile=profileName --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ipaddresses.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  ipaddresses.[N].id
    string    Endpoint ID, which is a UUID used to identify the endpoint
  ipaddresses.[N].ip
    string    IP address
  ipaddresses.[N].create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  ipaddresses.[N].update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  ipaddresses.[N].subnet_id
    string    Subnet ID
  ipaddresses.[N].error_info
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ipaddresses": [
    {
      "create_time": "2019-03-27T19:45:41.181",
      "error_info": null,
      "id": "ff80808169be2efb0169bef85d740015",
      "ip": "192.168.0.11",
      "status": "ACTIVE",
      "subnet_id": "485620bd-482a-43e7-9718-410079f860e2",
      "update_time": "2019-03-27T19:45:42.181"
    },
    {
      "create_time": "2019-03-27T19:45:41.181",
      "error_info": null,
      "id": "ff80808169be2efb0169bef85d740014",
      "ip": "192.168.0.10",
      "status": "ACTIVE",
      "subnet_id": "485620bd-482a-43e7-9718-410079f860e2",
      "update_time": "2019-03-27T19:45:42.181"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
