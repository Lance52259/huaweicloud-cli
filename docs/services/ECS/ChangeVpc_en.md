# ChangeVpc

Cloud server switching virtual cloud。

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/changevpc`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --vpc_id
    required    string    body    Virtual machine private cloud ID
  --nic.ip_address
    optional    string    body    IP address. Without this parameter, the IP address is automatically assigned.
  --nic.port_id
    optional    string    body    Network card ID, UUID format. When this field is not empty, it means the specified network card is mounted. port_id and subnet_id cannot be empty at the same time.
    The network card ID can be queried from the "Query Port List" section of the virtual private cloud.
    constraint:
    The network card must have a security group.
    The network card status must be DOWN.
    The vpcid of the network card must be consistent with the incoming vpcid.
    When port_id and subnet_id exist at the same time, port_id is used first. When the selected port_id is not empty, it means that the elastic network card is used at this time, and parameters such as security_groups and ip_address do not take effect.
  --nic.security_groups.[N].id
    optional    string    body    security group id
  --nic.subnet_id
    optional    string    body    Cloud server and cloud host add network card information.
    You need to specify the ID of the network (network) created under the virtual private cloud to which the cloud server cloud host belongs, in UUID format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ChangeVpc --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ChangeVpc --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nic": {
      "ip_address": "value",
      "port_id": "value",
      "security_groups": [
        {
          "id": "value"
        }
      ],
      "subnet_id": "value"
    },
    "vpc_id": "value"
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
hcloud ECS ChangeVpc --cli-profile=profileName --cli-jsonInput=request.json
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
