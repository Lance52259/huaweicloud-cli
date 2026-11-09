# CreateVirsubnetCidrReservation

A subnet CIDR reservation is an IP address range that you set aside from a subnet CIDR block. IP addresses in the subnet CIDR reservation will not be used by instances in the subnet. You can create a subnet CIDR reservation to reserve an IP address range for special scenarios.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/virsubnet-cidr-reservations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virsubnet_cidr_reservation.ip_version
    required    integer    body    **Definition**:
    IP version of a subnet CIDR reservation. Both IPv4 and IPv6 are supported.
    **Constraints**:
    N/A
    **Range**:
    - 4: IPv4.
    - 6: IPv6.
    **Default Value**:
    N/A
  --virsubnet_cidr_reservation.virsubnet_id
    required    string    body    **Definition**:
    ID of the subnet that a subnet CIDR reservation belongs to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --dry_run
    optional    boolean    body    **Definition**:
    Whether to only check the request.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Only the check request will be sent and no subnet CIDR reservation will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    - **false**: A request will be sent and a subnet CIDR reservation will be created.
    **Default Value**:
    false
  --virsubnet_cidr_reservation.cidr
    optional    string    body    **Definition**:
    CIDR block of a subnet CIDR reservation.
    **Constraints**:
    - The value is in CIDR block format. The minimum netmask value is the subnet netmask value plus 2, and the maximum netmask value is 32 (IPv4) or 128 (IPv6).
    - Either **cidr** or **mask** must be specified. If both are specified, the two values cannot conflict with each other.
    - A subnet CIDR reservation cannot contain the used IP addresses in the subnet and the reserved IP addresses by the system (the first and last two IP addresses in the subnet).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --virsubnet_cidr_reservation.description
    optional    string    body    **Definition**:
    Description of a subnet CIDR reservation.
    **Constraints**:
    The value can contain 0 to 255 characters and cannot contain angle brackets (< or >).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --virsubnet_cidr_reservation.mask
    optional    integer    body    **Definition**:
    Netmask of a subnet CIDR reservation.
    **Constraints**:
    - The value is an integer. The minimum netmask value is the subnet netmask value plus 2, and the maximum netmask value is 32 (IPv4) or 128 (IPv6).
    - Either **cidr** or **mask** must be specified. If both are specified, the two values cannot conflict with each other.
    - A subnet CIDR reservation cannot contain the used IP addresses in the subnet and the reserved IP addresses by the system (the first and last two IP addresses in the subnet).
    - If you specify a netmask when creating a subnet CIDR reservation, the system automatically allocates the bits of the difference between the value of **mask** and the specified netmask. For example, if the subnet CIDR block is 192.168.21.0/24, the subnet netmask is 24, and the specified netmask is 27, the system automatically allocates bits 25, 26, and 27. For example:
      - Bits 25 to 27 are allocated to 011. The subnet CIDR reservation is 192.168.21.96/27. 96 in binary is 0110 0000.
      - Bits 25 to 27 are allocated to 110. The subnet CIDR reservation is 192.168.21.192/27. 192 in binary is 1100 0000.
    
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

Run `hcloud VPC CreateVirsubnetCidrReservation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateVirsubnetCidrReservation/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "virsubnet_cidr_reservation": {
      "cidr": "string",
      "description": "string",
      "ip_version": 0,
      "mask": 0,
      "name": "string",
      "virsubnet_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateVirsubnetCidrReservation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
"{\n    \"virsubnet_cidr_reservation\": {\n        \"id\": \"ed4edb94-754c-7848-bb77-2d381906c535\",\n        \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n        \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n        \"ip_version\": 4,\n        \"cidr\": \"192.168.21.96/28\",\n        \"name\": \"test\",\n        \"description\": \"for test\",\n        \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n        \"created_at\": \"2024-09-09T11:56:27Z\",\n        \"updated_at\": \"2024-09-09T11:56:27Z\",\n    },\n    \"request_id\": \"fd48620df5f57b04917f2cc5ebeaf277\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
