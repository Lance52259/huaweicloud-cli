# UnEnrollUserFromIDP

Localized Users.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PATCH "https://ip:port/mo/api/moauth/v1/users/localization?user-name=xxx"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PATCH /mo/api/moauth/v1/users/localization`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user-id
    optional    string    query    userId.
  --user-name
    optional    string    query    userName.
```

## Examples

```bash
hcloud ManageOneOCHCS UnEnrollUserFromIDP --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "code": "NoSuchUser",
  "detail": null,
  "err_msg": null,
  "error_code": null,
  "hostId": "2",
  "message": "The target user does not exist.",
  "requestId": null,
  "resource": "adaa"
}
```
### Error response example (HTTP 403)

```json
{
  "code": 403,
  "errMsg": "no permission"
}
```

## Common Error Codes

No built-in error code data for this service.
