# AddVaultResource

This API is used to associate resources with a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/{{vault_id}}/addresources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --resources.[N].id
    required    string    body    ID of the resource to be backed up
  --resources.[N].type
    required    string    body    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  --resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  --resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    EVS disk ID. Only UUID is supported.
  --resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    OS type
  --resources.[N].name
    optional    string    body    Resource name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR AddVaultResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR AddVaultResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resources": [
      {
        "extra_info": {
          "exclude_volumes": [
            {}
          ],
          "include_volumes": [
            {
              "id": "string",
              "os_version": "string"
            }
          ]
        },
        "id": "string",
        "name": "string",
        "type": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR AddVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  add_resource_ids.[N]
    array<string>    List of resource IDs that have been added
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "add_resource_ids": [
    "97595625-198e-4e4d-879b-9d53f68ba551"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
