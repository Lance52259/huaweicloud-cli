# PublishApplicationMessage

This API is used to publish messages through an application.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `POST /v2/{{domain_id}}/applications/{{application_id}}/publish`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMNGLOBAL PublishApplicationMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL PublishApplicationMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hms": {
      "device_id_list": [
        {}
      ]
    },
    "message": "smn message content",
    "oppo": {
      "registration_id": [
        {}
      ]
    },
    "subject": "smn_msg_subject",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMNGLOBAL PublishApplicationMessage --cli-profile=profileName --cli-jsonInput=request.json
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
