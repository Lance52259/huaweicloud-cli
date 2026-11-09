# CreateMetadata

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to import a metadata file.

 This API is used to import a metadata file to IAM to implement federated identity authentication. The metadata file specifies API addresses and certificate information in compliance with the SAML 2.0 standard. To obtain the metadata file of your enterprise IdP, contact the enterprise administrator.


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3-ext/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/metadata`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateMetadata/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateMetadata/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_id": "ed7a77d365304f458f7d0a7909c6d889",
    "metadata": "\u003cmd:EntityDescript...",
    "xaccount_type": "string"
  },
  "path": {
    "idp_id": "value",
    "protocol_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateMetadata/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
