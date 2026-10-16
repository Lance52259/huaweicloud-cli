# ShowMetadata

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the metadata file imported to IAM for an identity provider.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3-ext/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/metadata`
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
```

## Examples

```bash
hcloud IAM ShowMetadata/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Metadata file ID.
  idp_id
    string    Identity provider ID.
  entity_id
    string    Value of entityID field in the metadata file.
  protocol_id
    string    Protocol ID.
  domain_id
    string    Account ID.
  xaccount_type
    string    Account source. This parameter is left blank by default.
  update_time
    string    Time when the metadata file is imported or updated.
  data
    string    Content of the metadata file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "$dataContent",
  "domain_id": "d78cbac186b744899480f25bd022f468",
  "entity_id": "https://idp.test.com/idp/shibboleth",
  "id": "11354739a6c940bc899fd9070ed1036d",
  "idp_id": "ACME",
  "protocol_id": "saml",
  "update_time": "2020-02-12T13:26:25.000000",
  "xaccount_type": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
