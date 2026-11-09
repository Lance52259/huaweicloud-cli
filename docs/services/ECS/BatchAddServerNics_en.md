# BatchAddServerNics

This API is used to add one or multiple NICs to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/nics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --nics.[N].efi_enable
    optional    boolean    body    Specifies enables the vRoCE capability of the NIC. Only the slave NIC is supported. The master NIC is not supported.
  --nics.[N].ip_address
    optional    string    body    Specifies the IP address. If this parameter is unavailable, the IP address is automatically assigned.
  --nics.[N].ipv6_bandwidth.id
    optional    string    body    Specifies the ID of an IPv6 bandwidth.
  --nics.[N].ipv6_enable
    optional    boolean    body    Indicates whether to support IPv6 addresses.
    
    If this parameter is set to true, the NIC supports IPv6 addresses.
  --nics.[N].port_id
    optional    string    body    Network card ID, UUID format. When this field is not empty, it means the specified network card is mounted. port_id and subnet_id cannot be empty at the same time.
    The network card ID can be queried from the "Query Port List" section of the virtual private cloud.
    constraint:
    The network card status must be DOWN.
    The vpcid of the network card must be consistent with the incoming vpcid.
    When port_id and subnet_id exist at the same time, port_id is used first. When the selected port_id is not empty, it means that the elastic network card is used at this time, and parameters such as security_groups and ip_address do not take effect.
  --nics.[N].security_groups.[N].id
    optional    string    body    Specifies the ID of the security group.
  --nics.[N].subnet_id
    optional    string    body    Specifies the information about the NICs to be added to an ECS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS BatchAddServerNics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS BatchAddServerNics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nics": [
      {
        "efi_enable": true,
        "ip_address": "1.1.1.1",
        "ipv6_bandwidth": {
          "id": "string"
        },
        "ipv6_enable": true,
        "port_id": "",
        "security_groups": [
          {
            "id": "string"
          }
        ],
        "subnet_id": "d32019d3-bc6e-4319-9c1d-6722fc136a23"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS BatchAddServerNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of an asynchronous request task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
