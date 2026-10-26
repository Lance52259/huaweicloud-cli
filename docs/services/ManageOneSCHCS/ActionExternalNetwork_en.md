# ActionExternalNetwork

Associate with an external network.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/available-external-networks/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates a cloud resource pool ID.
  --vdc_id
    required    string    body    Indicates the VDC ID.
  --associate_external_networks.[N]
    optional    array<string>    body    Indicates the IDs of external networks to be associated at a time.
  --unassociate_all
    optional    boolean    body    Indicates that all external networks are to be disassociated.
  --unassociate_external_networks.[N]
    optional    array<string>    body    Indicates the IDs of external networks to be disassociated at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ActionExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associate_external_networks": [
      {}
    ],
    "cloud_infra_id": "value",
    "unassociate_all": true,
    "unassociate_external_networks": [
      {}
    ],
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
