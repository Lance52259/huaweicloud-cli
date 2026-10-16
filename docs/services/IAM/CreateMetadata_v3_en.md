# CreateMetadata

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to import a metadata file.

 This API is used to import a metadata file to IAM to implement federated identity authentication. The metadata file specifies API addresses and certificate information in compliance with the SAML 2.0 standard. To obtain the metadata file of your enterprise IdP, contact the enterprise administrator.


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3-ext/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/metadata`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --idp_id
    required    string    path    Identity provider ID.
  --protocol_id
    required    string    path    Protocol ID.
  --domain_id
    required    string    body    Account ID.
  --metadata
    required    string    body    Metadata of the IdP server.
  --xaccount_type
    required    string    body    Account source. This parameter is left blank by default.
```

## Examples

1. Run `hcloud IAM CreateMetadata/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateMetadata/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain_id": "value",
    "metadata": "value",
    "xaccount_type": "value"
  },
  "path": {
    "idp_id": "value",
    "protocol_id": "value"
  }
}
```

```bash
hcloud IAM CreateMetadata/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  message
    string    Import result.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "message": "Import metadata successful"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
