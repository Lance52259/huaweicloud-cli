# ListAgencies

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list agencies that match specified conditions.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-AGENCY/agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    query    Account ID of the delegating party. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --name
    optional    string    query    Agency name. For details about how to obtain the agency name, see [Obtaining an Agency Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --page
    optional    integer    query    Page number for pagination query. The minimum value is 1. This parameter must be used together with per_page.
  --per_page
    optional    integer    query    Number of data records to be displayed on each page. The value range is from 1 to 500. This parameter must be used together with page.
  --trust_domain_id
    optional    string    query    Account ID of the delegated party. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM ListAgencies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListAgencies/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "name": "value",
    "page": 1,
    "per_page": 1,
    "trust_domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM ListAgencies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agencies.[N].create_time
    string    Time when the agency was created.
  agencies.[N].description
    string    Description of the agency.
  agencies.[N].domain_id
    string    ID of the delegating account.
  agencies.[N].duration
    string    Validity period of the agency. FOREVER and null indicate that the agency has unlimited validity. 24 indicates that the agency is valid only for one day.
  agencies.[N].expire_time
    string    Expiration time of the agency. The value null indicates that the agency has unlimited validity.
  agencies.[N].id
    string    Agency ID.
  agencies.[N].name
    string    Agency name.
  agencies.[N].trust_domain_id
    string    ID of the delegated account.
  agencies.[N].trust_domain_name
    string    Name of the delegated account.
  agencies.[N].agency_urn
    string    Agency URN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agencies": [
    {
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
