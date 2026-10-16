# UpdateVendorAccount

Update account information for all cloud service providers (Alibaba Cloud, AWS, Azure, HCS, etc.).

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/vendor-account/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud COC UpdateVendorAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateVendorAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_name": "value",
    "ak": "value",
    "sk": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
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
