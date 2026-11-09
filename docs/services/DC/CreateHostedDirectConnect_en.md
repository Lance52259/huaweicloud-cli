# CreateHostedDirectConnect

This API is used by partners to create hosted connections for their users. The creator must have the partner qualification and have an operations connection.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/hosted-connects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hosted_connect.bandwidth
    required    integer    body    Specifies the bandwidth size of the hosted connection in Mbit/s.
  --hosted_connect.hosting_id
    required    string    body    Specifies the ID of the operations connection on which the hosted connection is created.
  --hosted_connect.resource_tenant_id
    required    string    body    Specifies the project ID of the specified tenant for whom a hosted connection is to be created.
  --hosted_connect.vlan
    required    integer    body    Specifies the VLAN that will be allocated to the hosted connection.
  --hosted_connect.description
    optional    string    body    Provides supplementary information about the hosted connection.
  --hosted_connect.name
    optional    string    body    Specifies the hosted connection name.
  --hosted_connect.peer_location
    optional    string    body    Specifies the location of the on-premises facility at the other end of the connection, specific to the street or data center name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreateHostedDirectConnect --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateHostedDirectConnect --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hosted_connect": {
      "bandwidth": 500,
      "description": "connect to idc",
      "hosting_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
      "name": "Host-connect-001",
      "peer_location": "**Haidian District, Beijing**",
      "resource_tenant_id": "0605768a3300d5762f82c01180692873",
      "vlan": 2031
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
hcloud DC CreateHostedDirectConnect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID.
  hosted_connect.id
    string    Specifies the hosted connection ID.
  hosted_connect.tenant_id
    string    Specifies the ID of the project that the instance belongs to.
  hosted_connect.name
    string    Specifies the name of the hosted connection.
  hosted_connect.description
    string    Provides supplementary information about the hosted connection.
  hosted_connect.bandwidth
    integer    Specifies the bandwidth of the hosted connection, in Mbit/s.
  hosted_connect.location
    string    Specifies information about the Direct Connect location.
  hosted_connect.peer_location
    string    Specifies the location of the on-premises facility at the other end of the hosted connection, specific to the street or data center name in a city.
  hosted_connect.hosting_id
    string    Specifies the ID of the operations connection on which the hosted connection is created.
  hosted_connect.provider
    string    Specifies the provider of the leased line.
  hosted_connect.admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  hosted_connect.vlan
    integer    Specifies the VLAN that will be allocated to the hosted connection.
  hosted_connect.status
    string    Specifies the status of the hosted connection.
    
    - **BUILD**: The hosted connection has been enabled.
    - **ACTIVE**: The hosted connection is normal.
    - **DOWN**: The port of the operations connection on which the hosted connection is created goes down. There may be a line fault.
    - **ERROR**: The hosted connection is abnormal.
    - **PENDING_DELETE**: The hosted connection is being deleted.
    - **PENDING_UPDATE**: The hosted connection is being updated.
    - **PENDING_CREATE**: The hosted connection is being created.
  hosted_connect.apply_time
    string    Specifies when the hosted connection was requested. The UTC time format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  hosted_connect.create_time
    string    Specifies when the hosted connection was created. The UTC time format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  hosted_connect.provider_status
    string    Specifies the carrier status of the hosted connection. The value can be **ACTIVE** or **DOWN**.
  hosted_connect.port_type
    string    Specifies the type of the port used by the hosted connection. The value can be **1G**, **10G**, **40G**, or **100G**.
  hosted_connect.type
    string    Specifies the type of the connection. The value can be **standard** (a standard connection), **hosting** (an operations connection)[, **onestop_standard** (a full-service standard connection), **onestop_hosted** (a full-service operations connection),](tag:hws) or **hosted** (a hosted connection).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "hosted_connect": {
    "admin_state_up": true,
    "apply_time": "2022-04-22T06:36:06.000Z",
    "bandwidth": 0,
    "create_time": "2022-04-22T06:36:06.000Z",
    "description": "string",
    "hosting_id": "string",
    "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
    "location": "string",
    "name": "string",
    "peer_location": "string",
    "port_type": "10G",
    "provider": "string",
    "provider_status": "ACTIVE",
    "status": "BUILD",
    "tenant_id": "32f7402e18154ce5861c9989df956394",
    "type": "hosted",
    "vlan": 0
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
