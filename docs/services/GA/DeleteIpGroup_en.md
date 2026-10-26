# DeleteIpGroup

This API is used to delete an IP address group.
This API is an asynchronous API. The deletion is not complete even after a response is returned. You can call the API for querying the IP address group details to check whether the deletion is complete. If the IP address group status is not found, the IP address group has been deleted. If the IP address group is associated with a listener, disassociate the IP address group from the listener before deleting the IP address group.

- Service: GA (GA)
- API Version: v1
- Request: `DELETE /v1/ip-groups/{{ip_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
```

## Examples

```bash
hcloud GA DeleteIpGroup --cli-profile=profileName --ip_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
