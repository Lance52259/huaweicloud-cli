# ListRepoMembers

This interface is used to obtain the warehouse member list. You can search for a member by keyword.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_uuid
    required    string    path    Repository UUID, which is returned by the CreateRepository API.
  --page_index
    optional    integer    query    Indicates the page number.
  --page_size
    optional    integer    query    Size of Each Page
  --subject
    optional    string    query    Keyword entered for search
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepoMembers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepoMembers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_uuid": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "subject": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepoMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.total
    integer    Total Warehouse Members
  result.users.[N].description
    string    Warehouse Member Description
  result.users.[N].domain_id
    string    Tenant ID
  result.users.[N].domain_name
    string    Tenant Name
  result.users.[N].email
    string    Email
  result.users.[N].enabled
    string    Indicates whether a member is available.
  result.users.[N].name
    string    User Name
  result.users.[N].role
    integer    Repository user permission. The options are as follows: 30->common member, 40->administrator
  result.users.[N].user_id
    string    Specifies the user ID.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "total": 2,
    "users": [
      {
        "description": null,
        "domain_id": "159b65b41ead484d8ddff250a4731781",
        "domain_name": "devcloud_codehub_l00314597_01",
        "email": null,
        "enabled": null,
        "name": "devcloud_codehub_l00314597_01",
        "role": 40,
        "user_id": "5836"
      },
      {
        "description": null,
        "domain_id": "159b65b41ead484d8ddff250a4731781",
        "domain_name": "devcloud_codehub_l00314597_01",
        "email": null,
        "enabled": null,
        "name": "codehubtest11",
        "role": 30,
        "user_id": "6057"
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
