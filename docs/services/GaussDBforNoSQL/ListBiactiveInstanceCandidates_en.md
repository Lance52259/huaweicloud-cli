# ListBiactiveInstanceCandidates

This API is used to query candidate instances for which active-active relationships can be established in the target region.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/biactive-instance-candidates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. To obtain the value, call the Querying Instances and Details API. If no instance is available, call the Creating an Instance API to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_region_code
    required    string    query    **Definition**
    Code of the target region.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --data_sync_mode
    optional    string    query    **Definition**
    Data synchronization mode.
    **Constraints**
    N/A
    **Range**
    TABLE: table-level data synchronization.
    **Default Value**
    If this parameter is not specified, the instance-level data synchronization is used.
  --limit
    optional    integer    query    **Definition**
    Maximum number of instances that can be queried.
    **Constraints**
    N/A
    **Range**
    1–100.
    **Default Value**
    If this parameter is not transferred, the first 100 instances are queried by default.
  --offset
    optional    integer    query    **Definition**
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be greater than or equal to 0.
    **Range**
    N/A
    **Default Value**
    If this parameter is not transferred, the value is 0 by default.
  --target_instance_name
    optional    string    query    **Definition**
    Target instance name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "data_sync_mode": "value",
    "limit": 1,
    "offset": 1,
    "target_instance_name": "value",
    "target_region_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].actions.[N]
    array<string>    **Definition**
    Operations supported by the instance.
    **Range**
    N/A
  instances.[N].cidr
    string    **Definition**
    VPC CIDR block.
    **Range**
    N/A
  instances.[N].disk_size
    string    **Definition**
    Disk size, in GB.
    **Range**
    N/A
  instances.[N].id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  instances.[N].name
    string    **Definition**
    Instance name.
    **Range**
    N/A
  instances.[N].node_num
    integer    **Definition**
    Number of nodes.
    **Range**
    N/A
  instances.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  instances.[N].project_name
    string    **Definition**
    Project name.
    **Range**
    N/A
  instances.[N].ram
    string    **Definition**
    Memory size (GB).
    **Range**
    N/A
  instances.[N].region_code
    string    **Definition**
    Region.
    **Range**
    N/A
  instances.[N].status
    string    **Definition**
    Instance status.
    **Range**
    N/A
  instances.[N].used_disk_size
    string    **Definition**
    Used disk size in GB.
    **Range**
    N/A
  instances.[N].vcpus
    string    **Definition**
    Number of vCPUs.
    **Range**
    N/A
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "actions": [
        "RESTART"
      ],
      "cidr": "192.168.0.0/24",
      "disk_size": "100",
      "id": "f90458c41aea4c26a9dcbb5740f2ff76in12",
      "name": "geminidb-test",
      "node_num": 3,
      "project_id": "619d3e78f61b4be68bc5aa0b59edcf7b",
      "project_name": "nosql",
      "ram": "8192",
      "region_code": "cn-north-4",
      "status": "normal",
      "used_disk_size": "45",
      "vcpus": "2"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
