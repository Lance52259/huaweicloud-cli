# UpdateVendorAccount

Update account information for all cloud service providers (Alibaba Cloud, AWS, Azure, HCS, etc.).

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/vendor-account/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Unique ID.
  --account_name
    optional    string    body    Account Name
  --ak
    optional    string    body    Specifies the access key ID
  --sk
    optional    string    body    Access key password
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateVendorAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateVendorAccount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_name": "string",
    "ak": "string",
    "sk": "string"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    UUID assigned by CloudCMDB
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "688b32521c083f512c338cf2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
