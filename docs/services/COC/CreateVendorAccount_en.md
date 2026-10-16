# CreateVendorAccount

Create accounts with cloud service providers (such as Alibaba Cloud, AWS, Azure, and HCS).

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/vendor-account`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --account_id
    required    string    body    Account ID of the vendor
  --account_name
    required    string    body    account name
  --ak
    required    string    body    Specifies the access key ID
  --sk
    required    string    body    Access key password
  --vendor
    required    string    body    yunguang Commercial Information
```

## Examples

1. Run `hcloud COC CreateVendorAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateVendorAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_id": "value",
    "account_name": "value",
    "ak": "value",
    "sk": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC CreateVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
