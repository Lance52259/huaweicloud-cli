# DisassociateListener

This API is used to disassociate an IP address group from a listener.
This API is an asynchronous API. The disassociation is not complete even after a response is returned. You can call the API for querying the IP address group details to check whether the disassociation is complete. If the IP address group status is ACTIVE, the IP address group has been disassociated from the listener.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/ip-groups/{{ip_group_id}}/disassociate-listener`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --listener_id
    required    string    body    Specifies the listener ID.
```

## Examples

```bash
hcloud GA DisassociateListener --cli-profile=profileName --ip_group_id=value --listener_id=value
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
