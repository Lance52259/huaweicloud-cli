# UpdateVirsubnetCidrReservation

This API is used to update basic information about a subnet CIDR reservation, including the name and description.

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/virsubnet-cidr-reservations/{{virsubnet_cidr_reservation_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virsubnet_cidr_reservation_id
    required    string    path    **Definition**:
    ID of a subnet CIDR reservation.
    **Range**:
    N/A
  --dry_run
    optional    boolean    body    **Definition**:
    Whether to only check the request.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Only the check request will be sent and no subnet CIDR reservation will be updated. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
      - **false**: A request will be sent and a subnet CIDR reservation will be updated.
    **Default Value**:
    false
  --virsubnet_cidr_reservation.description
    optional    string    body    **Definition**:
    Description of a subnet CIDR reservation.
    **Constraints**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --virsubnet_cidr_reservation.name
    optional    string    body    **Definition**:
    Name of the subnet CIDR reservation.
    **Constraints**:
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods.
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateVirsubnetCidrReservation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateVirsubnetCidrReservation/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "virsubnet_cidr_reservation": {
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "project_id": "value",
    "virsubnet_cidr_reservation_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC UpdateVirsubnetCidrReservation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A
  virsubnet_cidr_reservation.id
    string    **Definition**:
    ID of a subnet CIDR reservation. Each subnet CIDR reservation comes with an ID, which uniquely identifies the subnet CIDR reservation.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservation.virsubnet_id
    string    **Definition**:
    ID of the subnet that a subnet CIDR reservation belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservation.vpc_id
    string    **Definition**:
    ID of the VPC that a subnet CIDR reservation belongs to.
    **Range**:
    The value is in UUID format with hyphens (-).
  virsubnet_cidr_reservation.ip_version
    integer    **Definition**:
    IP address version of a subnet CIDR reservation.
    **Range**:
    - 4: IPv4
    - 6: IPv6
  virsubnet_cidr_reservation.cidr
    string    **Definition**:
    CIDR block of a subnet CIDR reservation.
    **Range**:
    The value is in CIDR block format. The minimum netmask value is the subnet netmask value plus 2, and the maximum netmask value is 32 (IPv4) or 128 (IPv6).
  virsubnet_cidr_reservation.name
    string    **Definition**:
    Name of the subnet CIDR reservation.
    **Range**:
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods.
  virsubnet_cidr_reservation.description
    string    **Definition**:
    Description of a subnet CIDR reservation.
    **Range**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
  virsubnet_cidr_reservation.project_id
    string    **Definition**:
    ID of the project that a subnet CIDR reservation belongs to.
    **Range**:
    N/A
  virsubnet_cidr_reservation.created_at
    string    **Definition**:
    Time when a subnet CIDR reservation is created.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ssZ*.
  virsubnet_cidr_reservation.updated_at
    string    **Definition**:
    Time when the subnet CIDR reservation was last updated.
    **Range**:
    The value is a UTC time in the format of *yyyy-MM-ddTHH:mm:ssZ*.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "5e8c57bcfa0bd4798915cb5d7a37c1d9",
  "virsubnet_cidr_reservation": {
    "cidr": "192.168.21.96/28",
    "created_at": "2024-09-09T11:56:27Z",
    "description": "description-test-updated",
    "id": "ed4edb94-754c-7848-bb77-2d381906c535",
    "ip_version": 4,
    "name": "name-test-updated",
    "project_id": "11e8dd119c77479db890e266e68c1ecf",
    "updated_at": "2024-09-09T12:00:06Z",
    "virsubnet_id": "fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19",
    "vpc_id": "cef5d621-6c20-d5df-74e8-746271fba734"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
