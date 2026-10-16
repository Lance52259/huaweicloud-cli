# UpdateSubscriptionUser

This API is used to update a subscriber.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `PUT /v2/{{domain_id}}/subscription-users/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --id
    required    string    path    Specifies the subscriber ID.
  --group.[N]
    optional    array<string>    body    Specifies the subscriber's group. **group** can contain 1 to 32 characters, including only lowercase letters, digits, and underscores (_). **group** cannot start or end with an underscore, nor contain consecutive underscores.
  --name
    optional    string    body    Specifies the subscriber's name.
  --verification_code
    optional    string    body    Specifies the verification code received by the subscription endpoint.
```

## Examples

1. Run `hcloud SMNGLOBAL UpdateSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL UpdateSubscriptionUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group": [
      {}
    ],
    "name": "value",
    "verification_code": "value"
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud SMNGLOBAL UpdateSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "d143bb992f4e489ca847db86a6bc02f9"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## Common Error Codes

No built-in error code data for this service.
