# NovaShowFlavor

This API is used to query the details about an ECS flavor based on the flavor ID.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/flavors/{{flavor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --flavor_id
    required    string    path    flavor id
```

## Examples

```bash
hcloud ECS NovaShowFlavor --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavor.id
    string    Specifies the ID of the ECS flavor.
  flavor.name
    string    Specifies the name of the ECS flavor.
  flavor.vcpus
    integer    Specifies the number of vCPUs in the ECS flavor.
  flavor.ram
    integer    Specifies the memory size (MB) in the ECS flavor.
  flavor.disk
    integer    Specifies the system disk size in the ECS flavor.
    
    This parameter has not been used. Its default value is 0.
  flavor.swap
    string    Specifies the swap partition size required by the ECS flavor.
    
    This parameter has not been used. Its default value is "".
  flavor.OS-FLV-EXT-DATA:ephemeral
    integer    Specifies the temporary disk size. This is an extended attribute.
    
    This parameter has not been used. Its default value is 0.
  flavor.OS-FLV-DISABLED:disabled
    boolean    Specifies whether the ECS flavor has been disabled. This is an extended attribute.
    
    This parameter has not been used. Its default value is false.
  flavor.rxtx_factor
    number    Specifies the ratio of the available network bandwidth to the network hardware bandwidth of the ECS.
    
    This parameter has not been used. Its default value is 1.0.
  flavor.os-flavor-access:is_public
    boolean    Specifies whether a flavor is available to all tenants. This is an extended attribute.
    
    true: indicates that a flavor is available to all tenants.
    false: indicates that a flavor is available only to certain tenants.
    Default value: true
  flavor.links.[N].href
    string    Specifies the links of the corresponding resources.
  flavor.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor": {
    "OS-FLV-DISABLED:disabled": null,
    "OS-FLV-EXT-DATA:ephemeral": 0,
    "description": null,
    "disk": 80,
    "id": "104",
    "links": [
      {
        "href": "https://compute.Region.dc1.domainname.com/v2/a1d8bff5d3d240adab0665cf6843c770/flavors/104",
        "rel": "self"
      },
      {
        "href": "https://compute.Region.dc1.domainname.com/a1d8bff5d3d240adab0665cf6843c770/flavors/104",
        "rel": "bookmark"
      }
    ],
    "name": "m1.large",
    "os-flavor-access:is_public": null,
    "ram": 8192,
    "rxtx_cap": null,
    "rxtx_factor": null,
    "rxtx_quota": null,
    "swap": "",
    "vcpus": 4
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
