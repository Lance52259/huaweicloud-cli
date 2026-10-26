# GetSecurityToken

This API is used to obtain a temporary AK, SK, and security token through a user or an agency token. The temporary AK, SK, and security token are temporary access tokens issued by the system to users. The validity period ranges from 15 minutes to 24 hours. After a temporary access token expires, obtain a new one. The temporary AK, SK, and security token follow the principle of least privilege and can be used to temporarily access OBS. If a temporary AK or SK is used for authentication, the temporary AK, SK, and security token must be used at the same time, and the x-security-token field must be added to the request header.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /v3.0/OS-CREDENTIAL/securitytokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth.identity.assume_role.agency_name
    optional    string    body    Agency name
  --auth.identity.assume_role.domain_id
    optional    string    body    Domain ID
  --auth.identity.assume_role.domain_name
    optional    string    body    Domain name
  --auth.identity.assume_role.duration-seconds
    optional    string    body    Validity period of the AK, SK, and security token. Set the time unit to seconds. The value ranges from 15 minutes to 24 hours. The default value is 15 minutes.
  --auth.identity.assume_role.policy
    optional    object    body    Custom policy that defines the permissions assigned to the temporary access keys and security tokens (currently, the policy only applies to OBS). If this parameter is specified, the permissions assigned to the temporary access keys and security tokens are the intersection of permissions assigned to the specified agency and defined by this parameter. The value of policy can contain a maximum of 2048 characters.
  --auth.identity.assume_role.session_user.name
    optional    string    body    Username
  --auth.identity.methods.[N]
    optional    array<string>    body    Security token request method
  --auth.identity.token.duration-seconds
    optional    string    body    Validity period of the AK, SK, and security token. Set the time unit to seconds. The value ranges from 15 minutes to 24 hours. The default value is 15 minutes.
  --auth.identity.token.id
    optional    string    body    Common Token
  --auth.scope.domain.id
    optional    string    body    Specified domian id
  --auth.scope.domain.name
    optional    string    body    Specified domian name
  --auth.scope.project.id
    optional    string    body    Specified project name
  --auth.scope.project.name
    optional    string    body    Specified project name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS GetSecurityToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS GetSecurityToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "agency_name": "value",
          "domain_id": "value",
          "domain_name": "value",
          "duration-seconds": "value",
          "policy": "value",
          "session_user": {
            "name": "value"
          }
        },
        "methods": [
          {}
        ],
        "token": {
          "duration-seconds": "value",
          "id": "value"
        }
      },
      "scope": {
        "domain": {
          "id": "value",
          "name": "value"
        },
        "project": {
          "id": "value",
          "name": "value"
        }
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS GetSecurityToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "credential": {
    "access": "xxx",
    "expires_at": "2025-06-11T09:37:00.445000Z",
    "secret": "xxxxxx",
    "securitytoken": "xxxxxxxxx"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": 400,
    "message": "Json data invalid or input parameter invalid",
    "title": "Bad Request"
  }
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
    "message": "X-Auth-Token is invalid",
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
