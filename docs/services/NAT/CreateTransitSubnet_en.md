# CreateTransitSubnet

Creating a Transit Subnet.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/private-nat/transit-subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --transit_subnet.name
    required    string    body    Specifies the transit subnet name. The name can contain only digits, letters, underscores (_), and hyphens (-).
  --transit_subnet.virsubnet_id
    required    string    body    Specifies the transit subnet ID.
  --transit_subnet.virsubnet_project_id
    required    string    body    Specifies the ID of the project to which the transit subnet belongs. Only digits and lowercase letters are supported.
  --transit_subnet.description
    optional    string    body    Provides supplementary information about the transit subnet. The description can contain up to 255 characters and cannot contain angle brackets (<>).
  --transit_subnet.tags.[N].key
    optional    string    body    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --transit_subnet.tags.[N].value
    optional    string    body    Specifies the request ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT CreateTransitSubnet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT CreateTransitSubnet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "transit_subnet": {
      "description": "transit-subnet-description",
      "name": "transit-subnet_t1",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810"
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
hcloud NAT CreateTransitSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  transit_subnet.id
    string    Specifies the transit subnet ID.
  transit_subnet.name
    string    Specifies the transit subnet name.
  transit_subnet.description
    string    Provides supplementary information about the transit subnet.
  transit_subnet.virsubnet_project_id
    string    Specifies the ID of the project to which the transit subnet belongs.
  transit_subnet.project_id
    string    Specifies the project ID.
  transit_subnet.vpc_id
    string    Specifies the ID of the VPC to which the transit subnet belongs.
  transit_subnet.virsubnet_id
    string    Specifies the transit subnet ID.
  transit_subnet.cidr
    string    Specifies the CIDR block of the transit subnet.
  transit_subnet.type
    string    Specifies the transit subnet type. The value can only be VPC.
  transit_subnet.status
    string    Status of the transit subnet. The value can be active or inactive. Specify either status or description.
  transit_subnet.ip_count
    integer    Specifies the number of IP addresses that has been assigned from the transit subnet.
  transit_subnet.created_at
    string    Specifies when the transit subnet was assigned. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  transit_subnet.updated_at
    string    Specifies when the transit subnet was updated. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  transit_subnet.tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  transit_subnet.tags.[N].value
    string    Specifies the request ID.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "9882046a9b96f1405472e36d797e33dc",
  "transit_subnet": {
    "cidr": "192.168.1.0/24",
    "created_at": "2021-07-01T09:15:54Z",
    "description": "transit-subnet-description",
    "id": "48b55781-306c-4a90-9cc0-d376337fae4f",
    "ip_count": 0,
    "name": "transit-subnet_t1",
    "project_id": "aea5011c0bc2454d8645a560345da810",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "type": "VPC",
    "updated_at": "2021-04-01T09:15:54Z",
    "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
    "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
