# ShowAgency

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the details about an agency.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-AGENCY/agencies/{{agency_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Agency ID. For details about how to obtain an agency ID, see [Obtaining an Agency name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowAgency/v3 --cli-profile=profileName --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  agency.create_time
    string    Time when the agency was created.
  agency.description
    string    Description of the agency.
  agency.domain_id
    string    ID of the delegating account.
  agency.duration
    string    Validity period of the agency. FOREVER and null indicate that the agency has unlimited validity. 24 indicates that the agency is valid only for one day.
  agency.expire_time
    string    Expiration time of the agency. The value null indicates that the agency has unlimited validity.
  agency.id
    string    Agency ID.
  agency.name
    string    Agency name.
  agency.trust_domain_id
    string    ID of the delegated account.
  agency.trust_domain_name
    string    Name of the delegated account.
  agency.agency_urn
    string    Agency URN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency": {
    "create_time": "2020-01-04T03:37:16.000000",
    "description": "",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "0760a9e2a60026664f1fc0031f9f205e",
    "name": "IAMAgency",
    "trust_domain_id": "a2cd82a33fb043dc9304bf72a0f38f00",
    "trust_domain_name": "IAMDomainB"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
