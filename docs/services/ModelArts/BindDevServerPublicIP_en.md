# BindDevServerPublicIP

This API is used to bind an EIP to a Lite Server. It is used when you need to assign a fixed public IP address to a Lite Server so that the Lite Server can be accessed from the external network. Before using this API, ensure that the Lite Server has been created and is running, you have the permission to bind an EIP, and the specified EIP exists and is not used by other resources. After the binding, the EIP is bound to the Lite Server and the Lite Server can be accessed from the external network through the EIP. If the Lite Server does not exist, the Lite Server is stopped, the specified EIP does not exist or is in use, or you do not have the required permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/{{id}}/publicips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server ID.
    **Constraints**: Mandatory.
    **Range**: 1 to 64 characters.
    **Default Value**: N/A
  --public_ip_id
    optional    string    body    **Definition**: EIP ID.
    **Constraints**: Mandatory
    **Range**: 1 to 64 characters
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts BindDevServerPublicIP --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  public_ips.[N].id
    string    **Definition**: EIP ID.
    **Constraints**: Mandatory
    **Range**: 1 to 64 characters
    **Default Value**: N/A
  public_ips.[N].address
    string    **Definition**: EIP IP address.
    **Constraints**: Mandatory
    **Range**: 1 to 64 characters in standard IPv4 format.
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "public_ips": [
    {
      "address": "127.0.0.1",
      "id": "5341c073-5e19-4bcc-97c4-0c6d4cc78cca"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
