# QueryAgencyInfo

This API is used to query the trust information of a trusted agency.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3.0/OS-AGENCY/trusted-agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    Domain ID of the tenant creating the agency
  --name
    optional    string    query    Agency name
  --page
    optional    integer    query    Number of pages during pagination query. The value starts from 1. Default value 1.
  --per_page
    optional    string    query    Number of records queried on each page during pagination query, The value ranges from 1 to 20. Default value 20.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryAgencyInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryAgencyInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "name": "value",
    "page": 1,
    "per_page": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryAgencyInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
      "links": {
        "self": "https://www.example.com/v3/trusted-agencies/afca8ddf2e92469a8fd26a635da5206f"
      },
      "name": "exampleagency",
      "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
      "trust_domain_name": "exampledomain"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://www.example.com/v3/OS-AGENCY/trusted-agencies"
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
    "message": "You are not authorized to perform the requested action: identity:list_trusted_agencies",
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
