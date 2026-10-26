# ListEncodeServers

This API is used to query encoding services.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/encode-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --server_id
    optional    string    query    Specifies the unique identifier of the cloud phone server.
  --status
    optional    integer    query    Status list.
                 - **1**: running
    - 2: abnormal
    - 3: restarting
    - 4: frozen
    - 5: powered off
    - 100, 1014, 0: being created
  --type
    optional    integer    query    Encoding service type.
    - 0: server
    - 1: container
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListEncodeServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListEncodeServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "server_id": "value",
    "status": 1,
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ListEncodeServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  encode_servers.[N].encode_server_name
    string    Specifies the name of the encoding service. The name can contain a maximum of 64 bytes.
  encode_servers.[N].encode_server_id
    string    Specifies the unique ID of the encoding service. The ID can contain a maximum of 32 bytes.
  encode_servers.[N].encode_server_ip
    string    Specifies the IP address of the encoding service.
  encode_servers.[N].server_id
    string    Specifies the cloud phone server ID, which can contain a maximum of 32 bytes.
  encode_servers.[N].keypair_name
    string    Specifies the key pair for logging in to the encoding service.
  encode_servers.[N].type
    integer    Encoding service type.
    - 0: server
    - 1: container
  encode_servers.[N].status
    integer    Encoding service status.
                 - **1**: running
    - 2: abnormal
    - 3: restarting
    - 0, 4, 5: being created
  encode_servers.[N].access_infos.[N].listen_port
    integer    Specifies the listening port of the encoding service.
  encode_servers.[N].access_infos.[N].access_ip
    string    (Expired) Specifies the public IP address of the encoding service.
  encode_servers.[N].access_infos.[N].intranet_ip
    string    (Expired) Specifies the private IP address of the encoding service.
  encode_servers.[N].access_infos.[N].public_ip
    string    (New) Specifies the public IP address for accessing the encoding service.
  encode_servers.[N].access_infos.[N].server_ip
    string    (New) Specifies the private IP address for accessing the encoding service.
  encode_servers.[N].access_infos.[N].access_port
    integer    Specifies the port of the encoding service accessed by the public network.
  encode_servers.[N].access_infos.[N].type
    string    Specifies the port type of the encoding service. The value can be one of the following:
    - **adb**: ADB ports of the cloud phone
    - **vnc**: VNC ports of the cloud phone
    - **cph_app_server**: access ports of the cloud gaming client
    - **cph_h5_server**: H5 web page access ports of cloud gaming
    - **Others**: user-defined ports
  encode_servers.[N].access_infos.[N].server_ipv6
    string    (New) Specifies the private IPv6 address for accessing the encoding service.
  encode_servers.[N].encode_server_ipv6
    string    Specifies the IPv6 address of the encoding service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "encode_servers": [
    {
      "access_infos": [
        {
          "access_ip": "10.154.119.231",
          "access_port": 6902,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6902,
          "public_ip": "10.154.119.231",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port1"
        },
        {
          "access_ip": "172.31.240.115",
          "access_port": 6903,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6903,
          "public_ip": "",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port2"
        },
        {
          "access_ip": "172.31.240.115",
          "access_port": 6900,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6900,
          "public_ip": "",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port3"
        },
        {
          "access_ip": "100.68.0.235",
          "access_port": 6901,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6901,
          "public_ip": "100.68.0.235",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port4"
        }
      ],
      "encode_server_id": "00b00d1b35094f13b360cdfe15a9bfee",
      "encode_server_ip": "10.237.0.233",
      "encode_server_ipv6": "fd00::aed:e9",
      "encode_server_name": "ENCODE_SERVER_2",
      "keypair_name": "keyPair2",
      "server_id": "26fef5ef8f484e5fbd3d3974134b8091",
      "status": 1,
      "type": 0
    }
  ],
  "request_id": "4faba0b7f7cb4e829b18773718289b99"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
