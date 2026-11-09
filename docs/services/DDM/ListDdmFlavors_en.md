# ListDdmFlavors

This API is used to query DDM node classes available in an AZ.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available_zones
    optional    string    query    availability zone, example cn-southwest-244a,cn-southwest-244b.
  --engine_id
    optional    string    query    Engine ID, which can be obtained by calling the API for querying DDM engine information.At least one of the engine ID and engine version needs to be specified.
  --engine_version
    optional    string    query    Engine ID, which can be obtained by calling the API for querying DDM engine information.At least one of the engine ID and engine version needs to be specified.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 10.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListDdmFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListDdmFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "available_zones": "value",
    "engine_id": "value",
    "engine_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ListDdmFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavor_groups.[N].flavors.[N].az_infos.[N].code
    string    AZ code.
  flavor_groups.[N].flavors.[N].az_infos.[N].description
    string    AZ description.
  flavor_groups.[N].flavors.[N].az_infos.[N].status
    string    AZ status.
  flavor_groups.[N].flavors.[N].az_infos.[N].support_ipv6
    boolean    Supported ipv6.
  flavor_groups.[N].flavors.[N].id
    string    Flavor ID.
  flavor_groups.[N].flavors.[N].ram
    string    Memory size in GB.
  flavor_groups.[N].flavors.[N].spec_code
    string    VM flavor types recorded in DDM.
  flavor_groups.[N].flavors.[N].vcpus
    string    Number of vCPUs.
  flavor_groups.[N].group_type
    string    Compute resource architecture type. There are two architecture types: x86 and Arm.
  flavor_groups.[N].limit
    integer    Number of records displayed on each page.
  flavor_groups.[N].offset
    integer    Which page the server starts returning items.
  flavor_groups.[N].total
    integer    Total number of compute flavors.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor_groups": [
    {
      "flavors": [
        {
          "az_infos": [
            {
              "code": "cn-north-7a",
              "description": "AZ 1.",
              "status": "normal",
              "support_ipv6": true
            }
          ],
          "id": "a615922f-0ed8-369e-aad4-a595185febba",
          "ram": "8",
          "spec_code": "ddm.c6.xlarge.2",
          "vcpus": "4"
        }
      ],
      "group_type": "X86",
      "limit": 1,
      "offset": 0,
      "total": 4
    },
    {
      "flavors": [
        {
          "az_infos": [
            {
              "code": "cn-north-7a",
              "description": "AZ 1.",
              "status": "normal",
              "support_ipv6": true
            }
          ],
          "id": "29624422-c7d9-384c-afe1-8bda5e89c5cd",
          "ram": "4",
          "spec_code": "ddm.kc1.large.2",
          "vcpus": "2"
        }
      ],
      "group_type": "ARM",
      "limit": 1,
      "offset": 0,
      "total": 5
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
