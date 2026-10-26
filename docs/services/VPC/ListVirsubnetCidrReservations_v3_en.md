# ListVirsubnetCidrReservations

This API is used to query information about all subnet CIDR reservations, including the name and CIDR block.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/virsubnet-cidr-reservations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cidr
    optional    array<string>    query    **Definition**:
    CIDR block of a subnet CIDR reservation. This parameter can be used to filter subnet CIDR reservations. Multiple CIDR blocks can be specified.
    **Range**:
    N/A
  --description
    optional    array<string>    query    **Definition**:
    Description of a subnet CIDR reservation. This parameter can be used to filter subnet CIDR reservations. Multiple descriptions can be specified.
    **Range**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    ID of the enterprise project that a subnet CIDR reservation belongs to. This parameter is used to filter subnet CIDR reservations of an enterprise project.
    **Range**:
    - The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
    - To obtain the subnet CIDR reservations associated with all enterprise projects, specify **all_granted_eps**.
  --id
    optional    array<string>    query    **Definition**:
    ID of a subnet CIDR reservation. This parameter can be used to filter subnet CIDR reservations. Multiple IDs can be specified.
    **Range**:
    N/A
  --ip_version
    optional    array<integer>    query    **Definition**:
    IP address version of the subnet that a subnet CIDR reservation belongs to. This parameter can be used to filter subnet CIDR reservations. Multiple IP address versions can be specified.
    **Range**:
    - 4: IPv4 subnet CIDR reservations are filtered.
    - 6: IPv6 subnet CIDR reservations are filtered.
  --limit
    optional    integer    query    **Definition**:
    Number of resources on each page.
    **Range**:
    0 to 2000
  --marker
    optional    string    query    **Definition**:
    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    **Range**:
    ID of a subnet CIDR reservation.
  --name
    optional    array<string>    query    **Definition**:
    Name of the subnet CIDR reservation. This parameter can be used to filter subnet CIDR reservations. Multiple names can be specified.
    **Range**:
    N/A
  --virsubnet_id
    optional    array<string>    query    **Definition**:
    ID of the subnet that a subnet CIDR reservation belongs to. This parameter can be used to filter subnet CIDR reservations. Multiple IDs can be specified.
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVirsubnetCidrReservations/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVirsubnetCidrReservations/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVirsubnetCidrReservations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  virsubnet_cidr_reservations.[N].id
    string    **Definition**:
    ID of a subnet CIDR reservation. Each subnet CIDR reservation comes with an ID, which uniquely identifies the subnet CIDR reservation.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservations.[N].virsubnet_id
    string    **Definition**:
    ID of the subnet that a subnet CIDR reservation belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservations.[N].vpc_id
    string    **Definition**:
    ID of the VPC that a subnet CIDR reservation belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservations.[N].ip_version
    integer    **Definition**:
    IP address version of a subnet CIDR reservation.
    **Range**:
    - 4: IPv4
    - 6: IPv6
  virsubnet_cidr_reservations.[N].cidr
    string    **Definition**:
    CIDR block of a subnet CIDR reservation.
    **Range**:
    The value is in CIDR block format. The minimum netmask value is the subnet netmask value plus 2, and the maximum netmask value is 32 (IPv4) or 128 (IPv6).
  virsubnet_cidr_reservations.[N].name
    string    **Definition**:
    Name of the subnet CIDR reservation.
    **Range**:
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods.
  virsubnet_cidr_reservations.[N].description
    string    **Definition**:
    Description of a subnet CIDR reservation.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  virsubnet_cidr_reservations.[N].project_id
    string    **Definition**:
    ID of the project that a subnet CIDR reservation belongs to.
    **Range**:
    N/A
  virsubnet_cidr_reservations.[N].created_at
    string    **Definition**:
    Time when a subnet CIDR reservation is created.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ssZ*.
  virsubnet_cidr_reservations.[N].updated_at
    string    **Definition**:
    Time when the subnet CIDR reservation was last updated.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ssZ*.
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"virsubnet_cidr_reservations\": [\n        {\n            \"id\": \"987d7959-9c48-ad49-2fdd-bf4146d6ebc4\",\n            \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n            \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n            \"ip_version\": 4,\n            \"cidr\": \"192.168.21.96/28\",\n            \"name\": \"test\",\n            \"description\": \"for test\",\n            \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n            \"created_at\": \"2024-09-09T10:20:35Z\",\n            \"updated_at\": \"2024-09-09T10:20:35Z\",\n        },\n        {\n            \"id\": \"ed4edb94-754c-7848-bb77-2d381906c535\",\n            \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n            \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n            \"ip_version\": 4,\n            \"cidr\": \"192.168.21.128/27\",\n            \"name\": \"test2\",\n            \"description\": \"for test\",\n            \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n            \"created_at\": \"2024-09-09T11:56:27Z\",\n            \"updated_at\": \"2024-09-09T11:56:27Z\",\n        }\n    ],\n    \"page_info\": {\n        \"previous_marker\": \"987d7959-9c48-ad49-2fdd-bf4146d6ebc4\",\n        \"current_count\": 2\n    },\n    \"request_id\": \"5cd6bbc22313ccb6933540d6f9302d81\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
