# ListHtapFlavor

This API is used to query specifications of an HTAP instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/htap/flavors/{{engine_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --engine_name
    required    string    path    HTAP engine name.
    Value:
    - **star-rocks**
    - **click-house**
  --availability_zone_mode
    optional    string    query    AZ mode. Only **single** is supported.
  --spec_code
    optional    string    query    Specification code. If this parameter is specified, only the specified specification code is queried.
  --version_name
    optional    string    query    Database version. If this parameter is left blank, the default value **3.1.6.0** is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListHtapFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListHtapFlavor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine_name": "value",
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
hcloud GaussDB ListHtapFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].type
    string    Specification type. The value can be **arm**, **x86** or **generalX86**.
    
    **arm**: dedicated Arm specifications
    
    **x86**: dedicated x86 specifications
    
    **generalX86**: general-purpose x86 specifications
  flavors.[N].vcpus
    string    Number of vCPUs. For example, **1** indicates 1 vCPU.
  flavors.[N].ram
    string    Memory size, in GB.
  flavors.[N].id
    string    Specification ID, which is unique.
  flavors.[N].spec_code
    string    Resource specification code. Its value is same as the value of **flavor_ref**. Example: gaussdb.sr-be.xlarge.x86.4
    
    **gaussdb.sr** indicates the product.
    
    **xlarge** indicates the compute specifications (4 vCPUs).
    
    **x86** indicates the x86 architecture.
    
    **4** indicates the ratio of vCPUs to memory is 1:4.
  flavors.[N].version_name
    string    Database version.
  flavors.[N].instance_mode
    string    Instance type. The value can be **Cluster** or **Single**.
  flavors.[N].az_status.{*}
    string    Specification status in an AZ.
    
    **normal**: The specifications in the AZ are available.
    
    **unsupported**: The specifications are not supported by the AZ.
    
    **sellout**: The specifications in the AZ are sold out.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "de565db8-0a96-37ea-9388-61167624712c",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.sr-be.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.sr-fe.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "c50e8e15-f2fc-3b40-aca6-c98f07ce2ce0",
      "instance_mode": "Cluster",
      "ram": "32",
      "spec_code": "gaussdb.sr-be.2xlarge.x86.4",
      "type": "x86",
      "vcpus": "8",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "24059750-4280-3ee5-a44b-488b924633b4",
      "instance_mode": "Cluster",
      "ram": "32",
      "spec_code": "gaussdb.sr-fe.2xlarge.x86.4",
      "type": "x86",
      "vcpus": "8",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "a48c63dc-5563-3813-9e13-39d3301e56f4",
      "instance_mode": "Cluster",
      "ram": "64",
      "spec_code": "gaussdb.sr-be.4xlarge.x86.4",
      "type": "x86",
      "vcpus": "16",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "0ef44c01-f7a1-30f5-9f05-9e47094e8c1f",
      "instance_mode": "Cluster",
      "ram": "64",
      "spec_code": "gaussdb.sr-fe.4xlarge.x86.4",
      "type": "x86",
      "vcpus": "16",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "2bf6aa50-50da-3f27-91af-a8c873070537",
      "instance_mode": "Cluster",
      "ram": "128",
      "spec_code": "gaussdb.sr-fe.8xlarge.x86.4",
      "type": "x86",
      "vcpus": "32",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "9f52a065-aa93-371a-9975-959fedf6e24f",
      "instance_mode": "Cluster",
      "ram": "128",
      "spec_code": "gaussdb.sr-be.8xlarge.x86.4",
      "type": "x86",
      "vcpus": "32",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "709822e4-567f-3e85-b4af-cb099206c8e2",
      "instance_mode": "Cluster",
      "ram": "256",
      "spec_code": "gaussdb.sr-fe.16xlarge.x86.4",
      "type": "x86",
      "vcpus": "64",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "4e56e208-0226-34bb-b84d-035ab0497824",
      "instance_mode": "Cluster",
      "ram": "256",
      "spec_code": "gaussdb.sr-be.16xlarge.x86.4",
      "type": "x86",
      "vcpus": "64",
      "version_name": "8.0"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280434",
  "error_msg": "Invalid specification code."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
