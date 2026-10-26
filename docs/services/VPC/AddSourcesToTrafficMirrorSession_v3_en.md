# AddSourcesToTrafficMirrorSession

This API is used to add a traffic mirror source to a traffic mirror session

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/traffic-mirror-sessions/{{traffic_mirror_session_id}}/add-sources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --traffic_mirror_session_id
    required    string    path    traffic mirror session ID
  --traffic_mirror_session.traffic_mirror_sources.[N]
    required    array<string>    body    Traffic mirror source IDs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC AddSourcesToTrafficMirrorSession/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC AddSourcesToTrafficMirrorSession/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "traffic_mirror_session": {
      "traffic_mirror_sources": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "traffic_mirror_session_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC AddSourcesToTrafficMirrorSession/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_session.id
    string    Traffic mirror session ID
  traffic_mirror_session.project_id
    string    Project ID
  traffic_mirror_session.name
    string    Traffic mirror session name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  traffic_mirror_session.description
    string    Description of a traffic mirror session
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_session.traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_session.traffic_mirror_sources.[N]
    array<string>    Mirror source IDs. An elastic network interface can be used as a mirror source.
    Each mirror session can have up to 10 mirror sources by default.
  traffic_mirror_session.traffic_mirror_target_id
    string    Mirror target ID
  traffic_mirror_session.traffic_mirror_target_type
    string    Mirror target type
    The value can be eni (elastic network interface) or elb (private network load balancer).
  traffic_mirror_session.virtual_network_id
    integer    VNI, which is used to distinguish mirrored traffic of different sessions.
    Value range: 0-16777215. Default value: 1
  traffic_mirror_session.packet_length
    integer    Maximum transmission unit (MTU)
    Value range: 1-1460
    Default value: 96
  traffic_mirror_session.priority
    integer    Mirror session priority
    Value range: 1-32766
  traffic_mirror_session.enabled
    boolean    Whether to enable a mirror session
    The value can be true or false.
    Default value: false
  traffic_mirror_session.type
    string    Supported mirror source type
    The value can be eni (elastic network interface).
  traffic_mirror_session.created_at
    string    Time when a traffic mirror session is created
  traffic_mirror_session.updated_at
    string    Time when the traffic mirror session is updated
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "be17b2e9-098c-4b56-ac0c-97e6b6413f12",
  "traffic_mirror_session": {
    "created_at": "2023-02-23T06:57:39Z",
    "description": "",
    "enabled": true,
    "id": "e15a6e40-2580-4949-bf2a-55ee7cd49392",
    "name": "test-session",
    "packet_length": 96,
    "priority": 6,
    "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
    "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
    "traffic_mirror_sources": [
      "6134900d-31a6-4b71-8453-dbca7f26982a"
    ],
    "traffic_mirror_target_id": "1adbc9b3-df85-4343-948a-d129536fa309",
    "traffic_mirror_target_type": "eni",
    "type": "eni",
    "updated_at": "2023-02-23T06:57:39Z",
    "virtual_network_id": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
