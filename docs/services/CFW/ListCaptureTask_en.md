# ListCaptureTask

This API is used to query a packet capture task.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/capture-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListCaptureTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListCaptureTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.offset
    integer    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  data.total
    integer    Total number of packet capture tasks.
  data.records.[N].capture_size
    string    Packet size, for example, **500kb** or **500mb**.
  data.records.[N].created_date
    string    Packet capture task creation time, for example, 2024/08/31 10:17:30.
  data.records.[N].dest_address
    string    Destination address.
  data.records.[N].dest_address_type
    integer    Destination address type: **0** (IPv4), **1** (IPv6).
  data.records.[N].dest_port
    string    Destination port.
  data.records.[N].duration
    integer    Packet capture duration, in minutes.
  data.records.[N].is_deleted
    integer    Deleted or not: **0** (no), **1** (yes).
  data.records.[N].max_packets
    integer    Maximum number of captured packets.
  data.records.[N].modified_date
    string    Modification time, for example, 2024/08/31 10:17:30.
  data.records.[N].name
    string    Packet capture task name.
  data.records.[N].protocol
    integer    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].remaining_days
    integer    Remaining retention period (days).
  data.records.[N].source_address
    string    Source IP address.
  data.records.[N].source_address_type
    integer    Source address type: **0** (IPv4), **1** (IPv6).
  data.records.[N].source_port
    string    Source port.
  data.records.[N].status
    integer    Packet capture task status: **1** (successful), **2** (running), **4** (stopped), or **5** (ending).
  data.records.[N].task_id
    string    Packet capture task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "capture_size": "--",
        "created_date": "2024/06/04 11:23:50",
        "dest_address": "2.2.2.2",
        "dest_address_type": 0,
        "dest_port": "",
        "duration": 3,
        "is_deleted": 0,
        "max_packets": 100000,
        "modified_date": "2024/06/04 11:23:50",
        "name": "zhuabaotest",
        "protocol": -1,
        "remaining_days": 7,
        "source_address": "1.1.1.1",
        "source_address_type": 0,
        "source_port": "",
        "status": 2,
        "task_id": "24e6bb6d-d335-48fd-b9c7-bbaaa851d209"
      }
    ],
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
