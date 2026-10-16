# UpdatePayments

Submit the recharge information as the operation administrator. The recharge amount can be a positive or negative value.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/metering/v3.0/prepayment/payments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --accountId
    required    string    body    Account ID.
  --accountName
    required    string    body    Account
  --value
    required    string    body    Recharge amount. The value ranges from -999999999.999999 to 999999999.999999.
  --description
    optional    string    body    Description about the authentication.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdatePayments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdatePayments --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accountId": "value",
    "accountName": "value",
    "description": "value",
    "value": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdatePayments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
