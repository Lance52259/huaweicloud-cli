# GetUserToken

Obtain a user token after the username and password are authenticated. You can exchange a token with another one, or obtain a user token using assume_role.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /v3/auth/tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_gm
    optional    boolean    query    If IAM has a certificate using SM series cryptographic algorithms and is_gm is set to true, the SM series cryptographic algorithm token is returned. In other scenarios, the non-SM series cryptographic algorithm token is returned.
  --auth.identity.assume_role.domain_name
    optional    string    body    Specified domian name
  --auth.identity.assume_role.restrict.roles.[N]
    optional    array<string>    body    Permission information
  --auth.identity.assume_role.xrole_name
    optional    string    body    Agency name
  --auth.identity.methods.[N]
    optional    array<string>    body    -
  --auth.identity.password.user.domain.id
    optional    string    body    Specified domian id
  --auth.identity.password.user.domain.name
    optional    string    body    Specified domian name
  --auth.identity.password.user.name
    optional    string    body    name of a user
  --auth.identity.password.user.password
    optional    string    body    password used for login
  --auth.identity.token.id
    optional    string    body    IAM Token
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

Run `hcloud ManageOneSCHCS GetUserToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS GetUserToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "domain_name": "value",
          "restrict": {
            "roles": [
              {}
            ]
          },
          "xrole_name": "value"
        },
        "methods": [
          {}
        ],
        "password": {
          "user": {
            "domain": {
              "id": "value",
              "name": "value"
            },
            "name": "value",
            "password": "value"
          }
        },
        "token": {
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
  },
  "query": {
    "is_gm": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS GetUserToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "domain": {
      "id": "14215ee798a94bdf8132dd1e709c72cb",
      "name": "test"
    },
    "expires_at": "2026-02-26T00:53:56.763000Z",
    "issued_at": "2026-02-25T00:53:56.763000Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "fa163eb477ec3ecd0be8a88fdcfbc4ce",
        "name": "role1"
      },
      {
        "id": "fa163eb477ec3ecd0be8a88fe6fbc4d6",
        "name": "role2"
      },
      {
        "id": "fa163eb477ec3ecd0be8a88fdc3bc4cd",
        "name": "role3"
      }
    ],
    "user": {
      "domain": {
        "id": "14215ee798a94bdf8132dd1e709c72cb",
        "name": "test"
      },
      "id": "5681176a2c1b40e9bcbdb661103d0ab6",
      "name": "test"
    }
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
    "message": "Unauthorized. The username or password is wrong.",
    "title": "Unauthorized"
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
