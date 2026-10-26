# ExpandShare

This API is used to expand the capacity of a file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --extend.new_size
    required    integer    body    New capacity of the file system, in GiB
    
    For a previous-generation Standard or Performance file system, the capacity ranges from **500** to **32768** (in GiB), and the expansion increment is 100 GiB.
    
    For a previous-generation Standard-Enhanced or Performance-Enhanced file system, the capacity ranges from **10240** to **327680** (in GiB), and the expansion increment is 100 GiB.
    
    For a 20 MB/s/TiB file system, the capacity ranges from **3686** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, use 4915 GiB for a 4.8 TiB file system and 8601 GiB for a 8.4 TiB file system. The expansion increment is 1.2 TiB.
    
    For a 40 MB/s/TiB file system, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, use 4915 GiB for a 4.8 TiB file system and 8601 GiB for a 8.4 TiB file system. The expansion increment is 1.2 TiB.
    
    The capacity range and expansion increment of 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB and 125 MB/s/TiB file systems are the same as those of 40 MB/s/TiB file systems.
    
    For an HPC Cache file system, the capacity ranges from **4096** to **1048576** (in GiB). The desired capacity must be converted to GiB. The expansion increment is 1 TiB.
  --extend.bss_param.is_auto_pay
    optional    integer    body    Whether to enable automatic payment
  --extend.new_bandwidth
    optional    integer    body    New bandwidth, in GB. Only HPC Cache file systems support bandwidth change.
    The following bandwidths are supported: **2G**, **4G**, **8G**, **16G**, **24G**, **32G** and **48G**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo ExpandShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo ExpandShare --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extend": {
      "bss_param": {
        "is_auto_pay": 1
      },
      "new_bandwidth": 1,
      "new_size": 1
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo ExpandShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    ID of the SFS Turbo file system
  name
    string    Name of the SFS Turbo file system
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "67d4bd5e-7b2f-4c24-9a0b-c0038940c6f8",
  "name": "sfs-turbo-test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
