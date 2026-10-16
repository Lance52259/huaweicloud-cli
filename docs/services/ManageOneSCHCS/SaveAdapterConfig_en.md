# SaveAdapterConfig

Saving the configuration of an process interconnection.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/approval/v3.0/adapter-configs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --connect_uri
    required    string    body    Indicates the connectivity test interface URI of an process interconnection.
  --ip
    required    string    body    Indicates the IP of an process interconnection.
  --name
    required    string    body    Indicates the process interconnection name of an process interconnection.
  --port
    required    string    body    Indicates the port of an process interconnection.
  --protocol
    required    string    body    Indicates the interface protocol(ex. http or https) of an process interconnection.
  --start_uri
    required    string    body    Indicates the process start interface URI of an process interconnection.
  --system_type
    required    string    body    system type (system/manageone).
  --workflow_uri
    required    string    body    Indicates the process definition query interface URI of an process interconnection.
  --certificate
    optional    string    body    authentication mode (single/double/nocertNo. If protocol is set to http, set this parameter to nocert. If system_type is set to manageone, set this parameter to single.)
  --certificate_type
    optional    string    body    Indicates the authentication certificate type of an process interconnection. This parameter is an internal attribute. This parameter is not used in the request.
  --creator_id
    optional    string    body    Indicates ID of the creator. This parameter is an internal attribute. This parameter is not used in the request.
  --keystore
    optional    string    body    Indicates the name of client certificate. This parameter is mandatory when certificate is set to double.
  --keystore_id
    optional    string    body    Indicates the content of client certificate. This parameter is mandatory when a client certificate is available.
  --keystore_key
    optional    string    body    Indicates the truststore password of client certificate. This parameter is mandatory when a client certificate is available.
  --truststore
    optional    string    body    Indicates the name of server certificate. The value of system_type is custom. This parameter is mandatory when authentication is required.
  --truststore_key
    optional    string    body    Indicates the keystore password of server certificate. This parameter is mandatory when a server certificate is available.
  --truststorey_id
    optional    string    body    Indicates the content of server certificate. This parameter is mandatory when a server certificate is available.
```

## Examples

1. Run `hcloud ManageOneSCHCS SaveAdapterConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS SaveAdapterConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificate": "value",
    "certificate_type": "value",
    "connect_uri": "value",
    "creator_id": "value",
    "ip": "value",
    "keystore": "value",
    "keystore_id": "value",
    "keystore_key": "value",
    "name": "value",
    "port": "value",
    "protocol": "value",
    "start_uri": "value",
    "system_type": "value",
    "truststore": "value",
    "truststore_key": "value",
    "truststorey_id": "value",
    "workflow_uri": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS SaveAdapterConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
