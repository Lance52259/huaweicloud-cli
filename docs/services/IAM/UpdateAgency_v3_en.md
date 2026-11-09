# UpdateAgency

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify an agency.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-AGENCY/agencies/{{agency_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_id
    required    string    path    Agency ID. For details about how to obtain an agency ID, see [Obtaining an Agency name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --agency.description
    optional    string    body    Description of the agency, which must contain less than or equal to 255 characters. At least one of these four parameters must be specified for the agency.
  --agency.duration
    optional    object    body    Validity period of the agency. Unit: day. Default value: FOREVER.  FOREVER indicates that the agency has unlimited validity.  ONEDAY indicates that the agency is valid only for one day.  Specific days indicates that the agency has limited validity of, for example, 20 days.  The default value is null, which also means unlimited validity.
  --agency.trust_domain_id
    optional    string    body    ID of the delegated account. If both trust_domain_id and trust_domain_name are specified, trust_domain_name takes precedence. At least one of these four parameters must be specified for the agency.
  --agency.trust_domain_name
    optional    string    body    Name of the delegated account. If both trust_domain_id and trust_domain_name are specified, trust_domain_name takes precedence. At least one of these four parameters must be specified for the agency.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdateAgency/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateAgency/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": {
      "description": "IAMDescription",
      "duration": "FOREVER",
      "trust_domain_id": "35d7706cedbc49a18df0783d00269c20",
      "trust_domain_name": "IAMDomainB"
    }
  },
  "path": {
    "agency_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdateAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    object    Validity period of the agency. FOREVER and null indicate that the agency has unlimited validity. 24 indicates that the agency is valid only for one day.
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

### Successful response example (HTTP 200)

```json
{
  "agency": {
    "create_time": "2020-01-04T03:37:16.000000",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "ONEDAY",
    "expire_time": "2020-01-21T13:06:11.241588",
    "id": "0760a9e2a60026664f1fc0031f9f205e",
    "name": "IAMAgency",
    "trust_domain_id": "b2cd82a33fb043dc9304bf72a0f38f00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
