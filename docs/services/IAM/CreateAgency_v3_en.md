# CreateAgency

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to create an agency.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-AGENCY/agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency.domain_id
    required    string    body    ID of the delegating account.
  --agency.name
    required    string    body    Agency name, which must contain less than or equal to 64 characters.
  --agency.description
    optional    string    body    Description of the agency, which must contain less than or equal to 255 characters.
  --agency.duration
    optional    object    body    Validity period of the agency. Unit: day. Default value: FOREVER.  FOREVER indicates that the agency has unlimited validity.  ONEDAY indicates that the agency is valid only for one day.  Specific days indicates that the agency has limited validity of, for example, 20 days.  The default value is null, which also means unlimited validity.
  --agency.trust_domain_id
    optional    string    body    ID of the delegated account. Either trust_domain_id or trust_domain_name must be specified. If both of them are specified, trust_domain_name takes precedence.
  --agency.trust_domain_name
    optional    string    body    Name of the delegated account. Either trust_domain_id or trust_domain_name must be specified. If both of them are specified, trust_domain_name takes precedence.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateAgency/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateAgency/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": {
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "duration": "FOREVER",
      "name": "IAMAgency",
      "trust_domain_id": "35d7706cedbc49a18df0783d00269c20",
      "trust_domain_name": "IAMDomainB"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "agency": {
    "create_time": "2020-01-20T12:59:20.811642",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "078ade0fc20010004f8fc0034fad529d",
    "name": "IAMAgency",
    "trust_domain_id": "a2cd82a33fb043dc9304bf72a0f38f00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
