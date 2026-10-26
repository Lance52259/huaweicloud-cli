# ShowGaussMySqlFlavors

This API is used to query the specifications of a specified DB engine version.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/flavors/{{database_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --database_name
    required    string    path    DB engine.
  --availability_zone_mode
    required    string    query    AZ mode of the specifications. Currently, only **single** and **multi** are supported. The value is case-insensitive.
  --spec_code
    optional    string    query    Specification code.
  --version_name
    optional    string    query    Database version. Currently, only MySQL 8.0 is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_mode": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].vcpus
    string    Number of vCPUs. For example, **1** indicates 1 vCPU.
  flavors.[N].ram
    string    Memory size in GB.
  flavors.[N].type
    string    Specifies the flavor type. The value can be arm, x86, or generalX86.
    - arm: exclusive ARM specifications.
    - x86: exclusive x86 specifications.
    - generalX86: general-purpose x86 specifications.
  flavors.[N].id
    string    Specification ID, which is unique.
  flavors.[N].spec_code
    string    Resource specification code. Its value is same as the value of **flavor_ref**. For example: **gaussdb.mysql.xlarge.x86.4**.
  flavors.[N].version_name
    string    Database version number.
  flavors.[N].instance_mode
    string    Instance type. Currently, only the cluster type is supported.
  flavors.[N].az_status.{*}
    string    Specification status in an AZ.
    
    - **normal**: The specifications are available.
    - **unsupported**: The specifications are not supported.
    - **sellout**: The specifications are sold out.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.mysql.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
