# ListFlavors

This API is used to query and display the IDs of supported instance specifications.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/es-flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CSS ListFlavors/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].version
    string    Esasticsearch engine version. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  versions.[N].flavors.[N].cpu
    integer    Number of CPU cores of an instance.
  versions.[N].flavors.[N].ram
    integer    Memory size of an instance. Unit: GB
  versions.[N].flavors.[N].name
    string    Flavor name
  versions.[N].flavors.[N].region
    string    Available region
  versions.[N].flavors.[N].diskrange
    string    Disk capacity range of an instance
  versions.[N].flavors.[N].availableAZ
    string    AZ
  versions.[N].flavors.[N].flavor_id
    string    Flavor ID
  versions.[N].type
    string    Instance type. The options are **ess**, **ess-cold**, **ess-master**, and **ess-client**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "flavors": [
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 4,
          "diskrange": "40,2560",
          "flavor_id": "2d8daf1b-873f-4c2e-a7b9-2f9cbcf2f213",
          "name": "ess.spec-4u32g",
          "ram": 32,
          "region": "xx-xxx-xx"
        },
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 8,
          "diskrange": "80,5120",
          "flavor_id": "b3d33ec6-d58a-40f0-aa51-4f671ce64b2a",
          "name": "ess.spec-8u64g",
          "ram": 64,
          "region": "xx-xxx-xx"
        },
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 16,
          "diskrange": "160,10240",
          "flavor_id": "f74419ca-bc91-4558-b4e2-90eeefb37c6e",
          "name": "ess.spec-16u128g",
          "ram": 128,
          "region": "xx-xxx-xx"
        }
      ],
      "type": "ess",
      "version": "x.x.x"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
