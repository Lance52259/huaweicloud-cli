# UpdateSubscriptionUser

This API is used to update a subscriber.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `PUT /v2/{{domain_id}}/subscription-users/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMNGLOBAL UpdateSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL UpdateSubscriptionUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group": [
      {}
    ],
    "name": "SubscriptionUserName",
    "verification_code": "string"
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMNGLOBAL UpdateSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
