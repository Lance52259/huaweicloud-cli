# QueryAgency

This API is used to query an agency list based on specified conditions.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3.0/OS-AGENCY/agencies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    query    Current tenant ID
  --name
    optional    string    query    Agency name
```

## Examples

```bash
hcloud ManageOneSCHCS QueryAgency --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agencies": [
    {
      "create_time": "2017-01-04T09:09:15.000000",
      "description": " testsfdas ",
      "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
      "duration": null,
      "expire_time": null,
      "id": "afca8ddf2e92469a8fd26a635da5206f",
      "name": "exampleagency",
      "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
      "trust_domain_name": "exampledomain"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action: identity:list_agencies",
    "title": "Forbidden"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_msg": "404 Route Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
