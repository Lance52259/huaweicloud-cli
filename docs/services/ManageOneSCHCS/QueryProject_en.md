# QueryProject

This API is used to query project information based on the specified criteria.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    ID of an enterprise account to which a user belongs
  --enabled
    optional    string    query    Whether a project is enabled
  --name
    optional    string    query    Project name
  --page
    optional    integer    query    Page on which data needs to be queried. The minimum value is 1.
  --per_page
    optional    integer    query    Number of data records on each page. The value ranges from 1 to 5000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "enabled": "value",
    "name": "value",
    "page": 1,
    "per_page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "description": "",
      "domain_id": "301a89a6ae4f4e59bc74e722ad148db4",
      "enabled": true,
      "id": "006b298132f341faa6ae35df60d37505",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "d5b32f2ab4d34a0c92b8d4ccacdaa213",
      "enabled": true,
      "id": "006dcaaa7187435a9284d0c146f6008f",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "6414111ca356498699d8adfd857238b1",
      "enabled": true,
      "id": "006ef1aa3bed4dc180b42129da3966cf",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "d04d391d3c7149d099de5cc1ac2151f9",
      "enabled": true,
      "id": "007bc6f3b3c44db995c2399bc4256f09",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "0bea0b5dedc14ea8bae0c1d85ae13efa",
      "enabled": true,
      "id": "007fbf7fbae748819dddedc0586b4d44",
      "name": "cn-north-1"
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
    "message": "You are not authorized to perform the requested action: identity:xxxx",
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
