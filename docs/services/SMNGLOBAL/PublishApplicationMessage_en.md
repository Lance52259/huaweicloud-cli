# PublishApplicationMessage

This API is used to publish messages through an application.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `POST /v2/{{domain_id}}/applications/{{application_id}}/publish`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Specifies the unique application ID.
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --message
    required    string    body    Specifies the message content.
  --subject
    required    string    body    Specifies the message subject.
  --hms.device_id_list.[N]
    optional    array<string>    body    Specifies tokens of Huawei applications for receiving messages pushed. After integrating the HMS Core SDK during app development, you can use
    getToken(String appId, String scope) provided by the HMS Core SDK to obtain the token information of the app on the device.
  --oppo.registration_id.[N]
    optional    array<string>    body    ID list of OPPO devices to which messages are pushed.
  --xiaomi.registration_id.[N]
    optional    array<string>    body    ID list of OPPO devices to which messages are pushed.
```

## Examples

1. Run `hcloud SMNGLOBAL PublishApplicationMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL PublishApplicationMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "hms": {
      "device_id_list": [
        {}
      ]
    },
    "message": "value",
    "oppo": {
      "registration_id": [
        {}
      ]
    },
    "subject": "value",
    "xiaomi": {
      "registration_id": [
        {}
      ]
    }
  },
  "path": {
    "application_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud SMNGLOBAL PublishApplicationMessage --cli-profile=profileName --cli-jsonInput=request.json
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
  "request_id": "5fc195bdc95044ff8db540ad32e51805"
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
