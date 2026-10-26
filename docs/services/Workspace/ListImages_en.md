# ListImages

Queries the product images supported by Huawei Cloud Workspace.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --architecture
    optional    string    query    Image architecture: x86.
  --image_id
    optional    string    query    Image ID.
  --image_type
    optional    string    query    Image type.
    -gold: a public image
    -private: a private image
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 100 and defaults to 100.
  --offset
    optional    integer    query    Offset. The default value is 0.
  --os_type
    optional    string    query    OS of a product image, for example, Windows.
  --package_type
    optional    string    query    Package series.
  --platform
    optional    string    query    Image OS, for example, Windows.
  --sort_field
    optional    string    query    Field used for sorting the query results. The value can be **name** or **created_at** of the image. The default value is **name**.
  --sort_type
    optional    string    query    Whether the query results are sorted in ascending or descending order. Its value can be **desc** or **asc**. This parameter is used together with **sort_field** and defaults to **asc**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "architecture": "value",
    "image_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "package_type": "value",
    "platform": "value",
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  images.[N].id
    string    Image ID.
  images.[N].image_type
    string    Image type. The value can be **gold** (public image) or **private** (private image).
  images.[N].os_type
    string    OS type: **Linux**, **Windows**, or **Other**.
  images.[N].architecture
    string    OS architecture. The value can be **arm** or **x86**.
  images.[N].os_version
    string    OS version.
  images.[N].disk_format
    string    Image format: **vhd**, **raw**, **qcow2**, or **zvhd2**.
  images.[N].name
    string    Image name.
  images.[N].min_ram
    integer    Minimum memory size (MB) required for running the image. The parameter value depends on the ECS flavor. The value is generally set to 0.
  images.[N].min_disk
    integer    Minimum disk space (GB) required for running the image. The value ranges from 40 to 1024.
  images.[N].product_code
    string    Product code of the image.
  images.[N].created_at
    string    Creation time. The value is in UTC format.
  images.[N].kms_id
    string    KMS ID of the image.
  total_count
    integer    Number of objects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "images": [
    {
      "disk_format": "qcow2",
      "id": "d6b368bc-a24d-4fb5-a8fb-727356a53f33",
      "image_type": "gold",
      "min_disk": 50,
      "min_ram": 0,
      "name": "Euler_Online_Tenant_vAG",
      "os_type": "Linux",
      "os_version": "EulerOS 2.2 64bit"
    },
    {
      "disk_format": "qcow2",
      "id": "bef99a44-2b6a-4ef9-b1a2-204a4910e374",
      "image_type": "gold",
      "min_disk": 60,
      "min_ram": 0,
      "name": "FA-LZ-x86vAG-801temp",
      "os_type": "Linux",
      "os_version": "EulerOS 2.5 64bit"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
