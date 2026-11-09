# CreateNetworkInstance

This API is used to create a network instance.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/network-instances`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --network_instance.cidrs.[N]
    required    array<string>    body    CIDR block routes advertised by the network instance.
  --network_instance.cloud_connection_id
    required    string    body    Cloud connection ID.
  --network_instance.instance_id
    required    string    body    ID of the network instance (VPC or virtual gateway).
  --network_instance.project_id
    required    string    body    Project ID.
  --network_instance.region_id
    required    string    body    Region ID.
  --network_instance.type
    required    string    body    Type of the network instance to be loaded to a cloud connection.
    
    - **vpc**: VPC
    - **vgw**: virtual gateway
  --network_instance.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --network_instance.instance_domain_id
    optional    string    body    ID of the account that the network instance (VPC or virtual gateway) belongs to.
  --network_instance.name
    optional    string    body    Instance name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateNetworkInstance/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateNetworkInstance/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "network_instance": {
      "cidrs": [
        {}
      ],
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "description": "description",
      "instance_domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "project_id": "32f7402e18154ce5861c9989df956394",
      "region_id": "region-abc",
      "type": "vpc"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateNetworkInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID.
  network_instance.id
    string    Instance ID.
  network_instance.name
    string    Instance name.
  network_instance.description
    string    Resource description. Angle brackets (<>) are not allowed.
  network_instance.domain_id
    string    ID of the account that the instance belongs to.
  network_instance.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  network_instance.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  network_instance.cloud_connection_id
    string    Cloud connection ID.
  network_instance.instance_id
    string    ID of the network instance (VPC or virtual gateway).
  network_instance.instance_domain_id
    string    ID of the account that the network instance (VPC or virtual gateway) belongs to.
  network_instance.region_id
    string    Region ID.
  network_instance.project_id
    string    Project ID.
  network_instance.status
    string    Status of the network instance.
    
    - **ACTIVE**: The processing is successful.
    - **PENDING**: The network instance is being processed.
    - **ERROR**: The processing failed.
  network_instance.type
    string    Type of the network instance.
    
    - **vpc**: a VPC
    - **vgw**: a virtual gateway
  network_instance.cidrs.[N]
    array<string>    CIDR block routes advertised by the network instance.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "network_instance": {
    "cidrs": [
      "192.168.1.0/24"
    ],
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T09:33:15Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_domain_id": "",
    "instance_id": "XXX",
    "name": "",
    "project_id": "XXX",
    "region_id": "region-abc",
    "status": "ACTIVE",
    "type": "vpc",
    "updated_at": "2023-09-20T09:33:16Z"
  },
  "request_id": "c8fe3d71352e273915bfbd74ce58368a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
