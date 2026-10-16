# ListBaremetalFlavorDetailExtends

This API is used to query details about BMS flavors and extended flavor information. You can call this API to query the value of parameter baremetal:extBootType to check whether a flavor supports quick BMS provisioning.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    Specifies the AZ name.For details, see Regions and Endpoints.
```

## Examples

```bash
hcloud BMS ListBaremetalFlavorDetailExtends --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].id
    string    Specifies the ID of BMS flavor.
  flavors.[N].name
    string    Specifies the name of the BMS flavor.
  flavors.[N].vcpus
    string    Specifies the number of CPU cores in the BMS flavor.
  flavors.[N].ram
    integer    Specifies the memory size (MB) in the BMS flavor.
  flavors.[N].disk
    string    Specifies the system disk size in the BMS flavor. The value 0 indicates that the disk size is not limited.
  flavors.[N].swap
    string    This is a reserved attribute.
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    This is a reserved attribute.
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    This is a reserved attribute.
  flavors.[N].rxtx_factor
    number    This is a reserved attribute.
  flavors.[N].rxtx_quota
    string    This is a reserved attribute.
  flavors.[N].rxtx_cap
    string    This is a reserved attribute.
  flavors.[N].os-flavor-access:is_public
    boolean    Specifies whether the flavor is public. false indicates a private flavor and true indicates a public flavor.
  flavors.[N].links.[N].rel
    string    Specifies the shortcut link marker name. The value can be:self: resource link that contains the version number. It is used when immediate tracing is required. bookmark: resource link that can be stored for a long time.
  flavors.[N].links.[N].href
    string    Specifies the corresponding shortcut link.
  flavors.[N].links.[N].type
    string    Specifies the shortcut link type.
  flavors.[N].os_extra_specs.resource_type
    string    Specifies the resource type corresponding to the flavor. The value is ironic.
  flavors.[N].os_extra_specs.capabilities:cpu_arch
    string    Specifies the CPU architecture of the BMS. The value can be:x86_64 (applicable to x86 servers). aarch64 (applicable to ARM servers).
  flavors.[N].os_extra_specs.baremetal:disk_detail
    string    Specifies physical disk specifications.
  flavors.[N].os_extra_specs.capabilities:hypervisor_type
    string    Specifies a flavor of the Ironic type.
  flavors.[N].os_extra_specs.baremetal:__support_evs
    string    Specifies whether the BMS flavor supports EVS disks.truefalse
  flavors.[N].os_extra_specs.baremetal:extBootType
    string    Specifies the boot source of the BMS. LocalDisk:local disk. Volume:EVS disk (quick provisioning).
  flavors.[N].os_extra_specs.capabilities:board_type
    string    Specifies the type of the BMS flavor in the format of flavor abbreviation. For example, if the flavor name is physical.o2.medium, the flavor type is o2m.
  flavors.[N].os_extra_specs.baremetal:net_num
    string    Specifies the maximum number of NICs on the BMS.
  flavors.[N].os_extra_specs.baremetal:netcard_detail
    string    Specifies physical NIC specifications.
  flavors.[N].os_extra_specs.baremetal:cpu_detail
    string    Specifies physical CPU specifications.
  flavors.[N].os_extra_specs.baremetal:memory_detail
    string    Specifies physical memory specifications.
  flavors.[N].os_extra_specs.cond:operation:status
    string    Specifies the status of the BMS flavor. If this parameter is not set, its default value is normal. normal: indicates normal commercial use of the flavor. abandon: indicates that the flavor has been disabled (not displayed). sellout: indicates that the flavor has been sold out. obt: indicates that the flavor is under OBT. promotion: indicates the recommended flavor (commercial use, which is similar to normal).
  flavors.[N].os_extra_specs.cond:operation:az
    string    Specifies the BMS flavor status in an AZ. This parameter takes effect AZ-wide. If an AZ is not configured in this parameter, the value of the cond:operation:status parameter is used by default. Its format is az (xx). xx indicates the status of the BMS flavor in an AZ, and it is mandatory. If xx is not specified, the configuration is invalid. For example, a flavor is for commercial use in AZ 0 and AZ3, sold out in AZ1, for OBT in AZ2, and is canceled in other AZs. Then, set parameters as follows: cond:operation:status: abandon. cond:operation:az: az0(normal), az1(sellout), az2(obt), az3(promotion). NOTE:Configure this parameter if the flavor status in an AZ is different from the cond:operation:status value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": "0,",
      "disk": "6707",
      "id": "physical.kl1.3xlarge",
      "links": [
        {
          "href": "https://compute.Region.dc1.domainname.com/v2/bbf1946d374b44a0a2a95533562ba954/flavors/physical.kl1.3xlarge",
          "rel": "self",
          "type": null
        },
        {
          "href": "https://compute.Region.dc1.domainname.com/bbf1946d374b44a0a2a95533562ba954/flavors/physical.kl1.3xlarge",
          "rel": "bookmark",
          "type": null
        }
      ],
      "name": "physical.kl1.3xlarge",
      "os-flavor-access:is_public": false,
      "os_extra_specs": {
        "baremetal:__support_evs": "true",
        "baremetal:cpu_detail": "Intel Xeon E5-2667 V4 (2*8core* 3.2 GHz)",
        "baremetal:disk_detail": "SAS SSD:2*800G Raid 1 + NVMe SSD Card1.6T",
        "baremetal:extBootType": "LocalDisk",
        "baremetal:memory_detail": "256GB DDR4 RAM(GB)",
        "baremetal:net_num": "2",
        "baremetal:netcard_detail": "2 x 2*10GE",
        "capabilities:board_type": "o2m",
        "capabilities:cpu_arch": "x86_64",
        "capabilities:hypervisor_type": "ironic",
        "resource_type": "ironic"
      },
      "ram": 321729,
      "rxtx_cap": null,
      "rxtx_factor": 1,
      "rxtx_quota": null,
      "swap": "",
      "vcpus": "24"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
