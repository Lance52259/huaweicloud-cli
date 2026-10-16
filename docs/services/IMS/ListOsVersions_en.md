# ListOsVersions

This interface is used to query the list of compatible ECS OSs in the current region.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v1/cloudimages/os_version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --tag
    optional    string    query    Specifies the OS tag.
    You can query OSs with specified features based on the tag value. Possible values are as follows:
    bms: indicates the BMS OS versions supported by the image.
    uefi: indicates the OS versions that support the UEFI boot mode.
    If this parameter is not specified, all the supported OSs in the current region are to be queried.
```

## Examples

```bash
hcloud IMS ListOsVersions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].platform
    string    Specifies the OS platform.
  [N].version_list.[N].platform
    string    Specifies the OS platform.
  [N].version_list.[N].os_version_key
    string    Specifies the key value of the OS. The default key value is the value of os_version.
  [N].version_list.[N].os_version
    string    Specifies the complete OS information.
  [N].version_list.[N].os_bit
    integer    Specifies the OS bit.
  [N].version_list.[N].os_type
    string    Specifies the OS type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "platform": "SUSE",
    "version_list": [
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 15 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 15 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP3 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP3 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP2 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP2 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP1 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP1 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP4 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP4 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP3 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP3 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP3 32bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP3 32bit",
        "platform": "SUSE"
      }
    ]
  },
  {
    "platform": "Other",
    "version_list": [
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "Other(32 bit)",
        "os_version_key": "Other(32 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "Other(64 bit)",
        "os_version_key": "Other(64 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "Other Linux(32 bit)",
        "os_version_key": "Other Linux(32 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "Other Linux(64 bit)",
        "os_version_key": "Other Linux(64 bit)",
        "platform": "Other"
      }
    ]
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
