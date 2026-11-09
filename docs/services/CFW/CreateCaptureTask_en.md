# CreateCaptureTask

Create a packet capture task. Each task can be executed only once.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/capture-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --destination.address
    required    string    body    Address.
  --destination.address_type
    required    integer    body    Destination address type: **0** (IPv4), **1** (IPv6).
  --destination.type
    required    integer    body    Input address type. Currently, its value can only be **0** (manual).
  --duration
    required    integer    body    Packet capture duration, in minutes.
  --max_packets
    required    integer    body    Maximum number of captured packets.
  --name
    required    string    body    Packet capture task name.
  --service.protocol
    required    integer    body    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  --source.address
    required    string    body    Address.
  --source.address_type
    required    integer    body    Destination address type: **0** (IPv4), **1** (IPv6).
  --source.type
    required    integer    body    Input address type. Currently, its value can only be **0** (manual).
  --service.dest_port
    optional    string    body    Destination port.
  --service.source_port
    optional    string    body    Source port.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW CreateCaptureTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW CreateCaptureTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "destination": {
      "address": "string",
      "address_type": 0,
      "type": 0
    },
    "duration": 0,
    "max_packets": 0,
    "name": "string",
    "service": {
      "dest_port": "string",
      "protocol": 0,
      "source_port": "string"
    },
    "source": {
      "address": "string",
      "address_type": 0,
      "type": 0
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW CreateCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Firewall ID.
  data.name
    string    Firewall name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
    "name": "test"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
