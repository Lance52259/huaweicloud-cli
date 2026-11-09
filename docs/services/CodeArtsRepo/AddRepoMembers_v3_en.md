# AddRepoMembers

The invoking party codehubportal adds a repository member.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v1/repositories/{{repository_uuid}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_uuid
    required    string    path    Repository UUID, which is returned by the CreateRepository API.
  --users.[N].domain_id
    optional    string    body    Tenant ID of a user.
  --users.[N].domain_name
    optional    string    body    Tenant name of the user
  --users.[N].id
    optional    string    body    ID of the user to be added.
  --users.[N].name
    optional    string    body    Name of the user to be added
  --users.[N].role
    optional    integer    body    Permission of the user to be added. The options are as follows: 30->common member, 40->administrator
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddRepoMembers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddRepoMembers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "domain_id": "string",
        "domain_name": "string",
        "id": "string",
        "name": "string",
        "role": 0
      }
    ]
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddRepoMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.[N].id
    string    Specifies the user ID.
  result.[N].message
    string    Creating Warehouse Member Information
  result.[N].name
    string    User Name
  result.[N].status
    string    Creating a Warehouse Member Status
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "id": "87b3dc2019f04ee788cb635eb26154ca",
    "message": "add user success",
    "name": null,
    "status": "success"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
