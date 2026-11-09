# BatchShowPhoneConnectInfos

This API is used to obtain the cloud phone access information.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/batch-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --client_type
    required    string    body    Specifies the type of the client that needs to access the cloud phone.
    - **ANDROID**: Android SDK
    - **WINDOWS**: Microsoft Windows SDK
    - **H5_MOBILE**: H5 SDK for mobile terminals
    - **H5_PC**: H5 SDK for PCs
    - **iOS**: iOS SDK
  --phone_ids.[N]
    required    array<string>    body    Specifies the **phone_id** array. A maximum of 10 cloud phone IDs can be requested at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH BatchShowPhoneConnectInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH BatchShowPhoneConnectInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_type": "ANDROID",
    "phone_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH BatchShowPhoneConnectInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  connect_infos.[N].phone_id
    string    Specifies the unique ID of the cloud phone.
  connect_infos.[N].access_info.access_ip
    string    Specifies the EIP for accessing the cloud phone.
  connect_infos.[N].access_info.intranet_ip
    string    Specifies the virtual IP address for accessing the cloud phone.
  connect_infos.[N].access_info.access_ipv6
    string    Specifies the IPv6 address of the cloud phone server.
  connect_infos.[N].access_info.access_port
    integer    Specifies the port for accessing the cloud phone.
  connect_infos.[N].access_info.session_id
    string    Specifies the ID of the session accessed this time.
  connect_infos.[N].access_info.timestamp
    string    Specifies the timestamp.
  connect_infos.[N].access_info.ticket
    string    Specifies the signature token.
  errors.[N].phone_id
    string    Specifies the cloud phone ID.
  errors.[N].error_code
    string    Specifies the error code.
  errors.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connect_infos": [
    {
      "access_info": {
        "access_ip": "213.32.43.22",
        "access_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
        "access_port": 14308,
        "intranet_ip": "192.168.0.25",
        "session_id": "9864567a7bab40f34711234cb8087474",
        "ticket": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
        "timestamp": "122478329742"
      },
      "phone_id": "1564567b8bab40f34711234cb80d8574"
    }
  ],
  "errors": [
    {
      "error_code": "CPS.0018",
      "error_msg": "Access info not found.",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "error_code": "CPS.0005",
      "error_msg": "Phone not found.",
      "phone_id": "1234567b8bab40ffb711234cb8654321"
    }
  ],
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
