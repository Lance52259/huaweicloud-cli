# DeleteIpAddressGroupForce

This API is used to forcibly delete an IP address group. If the IP address group to be deleted has associated security group rules, the IP address group and its associated rules will be deleted together.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/vpc/address-groups/{{address_group_id}}/force`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address_group_id
    required    string    path    ID of the IP address group to be deleted, which uniquely identifies the IP address group.
```

## Examples

```bash
hcloud VPC DeleteIpAddressGroupForce/v3 --cli-profile=profileName --project_id=value --address_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
